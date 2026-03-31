package app

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"cehui/internal/probe"
)

func TestRunIncludesHTTP10AndHTTP20(t *testing.T) {
	t.Parallel()

	http10Addr, closeHTTP10 := startHTTP10Mock(t)
	defer closeHTTP10()

	http2Server := startHTTP2Mock(t)
	defer http2Server.Close()

	http10Host, http10Port := splitHostPort(t, http10Addr)
	http2Host, http2Port := splitHostPortFromURL(t, http2Server.URL)

	if http10Host != http2Host {
		t.Fatalf("expected same host for both mock servers, got %s and %s", http10Host, http2Host)
	}

	outputPath := filepath.Join(t.TempDir(), "dataset.jsonl")
	cfg := Config{
		CIDR:        fmt.Sprintf("%s/32", http10Host),
		Ports:       fmt.Sprintf("%d,%d", http10Port, http2Port),
		Timeout:     2 * time.Second,
		Concurrency: 10,
		Output:      outputPath,
		BodyLimit:   4096,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := Run(ctx, cfg); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	assets := readAssets(t, outputPath)
	if len(assets) == 0 {
		t.Fatalf("expected at least one asset")
	}

	protocols := make([]string, 0, len(assets))
	for _, asset := range assets {
		protocols = append(protocols, asset.Protocol)
		if asset.IP == "" || asset.Port == 0 {
			t.Fatalf("invalid ip/port in asset: %+v", asset)
		}
		if asset.Body == "" {
			t.Fatalf("body should not be empty: %+v", asset)
		}
		if len(asset.Header) == 0 {
			t.Fatalf("header should not be empty: %+v", asset)
		}
	}

	if !slices.Contains(protocols, "HTTP/1.0") {
		t.Fatalf("output does not include HTTP/1.0 asset, protocols=%v", protocols)
	}
	if !slices.Contains(protocols, "HTTP/2.0") {
		t.Fatalf("output does not include HTTP/2.0 asset, protocols=%v", protocols)
	}
}

func startHTTP10Mock(t *testing.T) (string, func()) {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	stopCh := make(chan struct{})
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				select {
				case <-stopCh:
					return
				default:
					return
				}
			}
			go handleHTTP10Conn(conn)
		}
	}()

	return ln.Addr().String(), func() {
		close(stopCh)
		_ = ln.Close()
	}
}

func handleHTTP10Conn(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))

	reader := bufio.NewReader(conn)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		if line == "\r\n" {
			break
		}
	}

	body := `{"models":[{"name":"llama3"}],"service":"ollama"}`
	resp := fmt.Sprintf(
		"HTTP/1.0 200 OK\r\nContent-Type: application/json\r\nServer: ollama\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s",
		len(body),
		body,
	)
	_, _ = conn.Write([]byte(resp))
}

func startHTTP2Mock(t *testing.T) *httptest.Server {
	t.Helper()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" && r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Server", "ollama")
		_, _ = w.Write([]byte(`{"models":[{"name":"llama3"}],"service":"ollama"}`))
	})

	server := httptest.NewUnstartedServer(handler)
	server.EnableHTTP2 = true
	server.StartTLS()
	return server
}

func splitHostPort(t *testing.T, addr string) (string, int) {
	t.Helper()
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatalf("SplitHostPort(%q): %v", addr, err)
	}
	portNum, err := parsePort(port)
	if err != nil {
		t.Fatalf("parse port %q: %v", port, err)
	}
	return host, portNum
}

func splitHostPortFromURL(t *testing.T, rawURL string) (string, int) {
	t.Helper()
	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("url.Parse(%q): %v", rawURL, err)
	}
	return splitHostPort(t, parsed.Host)
}

func parsePort(raw string) (int, error) {
	var port int
	_, err := fmt.Sscanf(strings.TrimSpace(raw), "%d", &port)
	return port, err
}

func readAssets(t *testing.T, outputPath string) []probe.Asset {
	t.Helper()

	file, err := os.Open(outputPath)
	if err != nil {
		t.Fatalf("open output: %v", err)
	}
	defer file.Close()

	decoder := jsonlDecoder{scanner: bufio.NewScanner(file)}
	assets := make([]probe.Asset, 0, 4)
	for decoder.Next() {
		asset, err := decoder.Asset()
		if err != nil {
			t.Fatalf("decode asset: %v", err)
		}
		assets = append(assets, asset)
	}
	if err := decoder.Err(); err != nil {
		t.Fatalf("scan output: %v", err)
	}
	return assets
}

type jsonlDecoder struct {
	scanner *bufio.Scanner
	line    string
}

func (d *jsonlDecoder) Next() bool {
	if !d.scanner.Scan() {
		return false
	}
	d.line = d.scanner.Text()
	return true
}

func (d *jsonlDecoder) Asset() (probe.Asset, error) {
	var asset probe.Asset
	if err := json.Unmarshal([]byte(d.line), &asset); err != nil {
		return probe.Asset{}, err
	}
	return asset, nil
}

func (d *jsonlDecoder) Err() error {
	return d.scanner.Err()
}
