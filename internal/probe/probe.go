package probe

import (
	"bufio"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Variant struct {
	Scheme   string
	Protocol string
}

type Result struct {
	Protocol   string
	Scheme     string
	Path       string
	StatusCode int
	Header     http.Header
	Body       []byte
	URL        string
}

type Asset struct {
	IP          string              `json:"ip"`
	Port        int                 `json:"port"`
	Host        string              `json:"host"`
	Domain      string              `json:"domain"`
	Body        string              `json:"body"`
	Header      map[string][]string `json:"header"`
	Protocol    string              `json:"protocol"`
	Scheme      string              `json:"scheme"`
	StatusCode  int                 `json:"status_code"`
	Server      string              `json:"server"`
	Fingerprint []string            `json:"fingerprint"`
	MatchedAt   string              `json:"matched_at"`
}

type Request struct {
	Host      string
	Port      int
	Path      string
	Timeout   time.Duration
	BodyLimit int
	Variant   Variant
}

func Probe(ctx context.Context, req Request) (Result, error) {
	switch req.Variant.Protocol {
	case "HTTP/1.0":
		return probeHTTP10(ctx, req)
	case "HTTP/2.0":
		return probeHTTP20(ctx, req)
	default:
		return Result{}, fmt.Errorf("unsupported protocol: %s", req.Variant.Protocol)
	}
}

func DefaultVariants() []Variant {
	return []Variant{
		{Scheme: "http", Protocol: "HTTP/1.0"},
		{Scheme: "http", Protocol: "HTTP/2.0"},
		{Scheme: "https", Protocol: "HTTP/1.0"},
		{Scheme: "https", Protocol: "HTTP/2.0"},
	}
}

func probeHTTP10(ctx context.Context, req Request) (Result, error) {
	address := net.JoinHostPort(req.Host, fmt.Sprintf("%d", req.Port))
	dialer := &net.Dialer{Timeout: req.Timeout}

	var conn net.Conn
	var err error
	if req.Variant.Scheme == "https" {
		conn, err = tls.DialWithDialer(dialer, "tcp", address, &tls.Config{
			InsecureSkipVerify: true, //nolint:gosec
		})
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", address)
	}
	if err != nil {
		return Result{}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(req.Timeout))

	requestLine := fmt.Sprintf(
		"GET %s HTTP/1.0\r\nHost: %s\r\nUser-Agent: cehui/0.1\r\nConnection: close\r\n\r\n",
		req.Path,
		req.Host,
	)
	if _, err := io.WriteString(conn, requestLine); err != nil {
		return Result{}, err
	}

	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()

	if !(resp.ProtoMajor == 1 && resp.ProtoMinor == 0) {
		return Result{}, fmt.Errorf("response protocol is %s, expected HTTP/1.0", resp.Proto)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, int64(req.BodyLimit)))
	if err != nil {
		return Result{}, err
	}

	return Result{
		Protocol:   "HTTP/1.0",
		Scheme:     req.Variant.Scheme,
		Path:       req.Path,
		StatusCode: resp.StatusCode,
		Header:     copyHeaders(resp.Header),
		Body:       body,
		URL:        buildURL(req.Variant.Scheme, req.Host, req.Port, req.Path),
	}, nil
}

func probeHTTP20(ctx context.Context, req Request) (Result, error) {
	transport := &http.Transport{
		Proxy: nil,
		DialContext: (&net.Dialer{
			Timeout: req.Timeout,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		TLSHandshakeTimeout:   req.Timeout,
		ResponseHeaderTimeout: req.Timeout,
		DisableCompression:    true,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, //nolint:gosec
			NextProtos:         []string{"h2", "http/1.1"},
		},
	}
	defer transport.CloseIdleConnections()

	client := &http.Client{
		Timeout:   req.Timeout,
		Transport: transport,
	}

	u := buildURL(req.Variant.Scheme, req.Host, req.Port, req.Path)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return Result{}, err
	}
	httpReq.Header.Set("User-Agent", "cehui/0.1")

	resp, err := client.Do(httpReq)
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()

	if resp.ProtoMajor != 2 {
		return Result{}, fmt.Errorf("response protocol is %s, expected HTTP/2.0", resp.Proto)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, int64(req.BodyLimit)))
	if err != nil {
		return Result{}, err
	}

	return Result{
		Protocol:   "HTTP/2.0",
		Scheme:     req.Variant.Scheme,
		Path:       req.Path,
		StatusCode: resp.StatusCode,
		Header:     copyHeaders(resp.Header),
		Body:       body,
		URL:        u,
	}, nil
}

func buildURL(scheme, host string, port int, path string) string {
	u := url.URL{
		Scheme: scheme,
		Host:   net.JoinHostPort(host, fmt.Sprintf("%d", port)),
		Path:   path,
	}
	return u.String()
}

func copyHeaders(in http.Header) http.Header {
	out := make(http.Header, len(in))
	for k, values := range in {
		copied := make([]string, 0, len(values))
		for _, value := range values {
			copied = append(copied, strings.TrimSpace(value))
		}
		out[k] = copied
	}
	return out
}
