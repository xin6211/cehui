package scanner

import (
	"context"
	"time"

	"cehui/internal/fingerprint"
	"cehui/internal/probe"
	"cehui/internal/target"
)

type Config struct {
	Timeout   time.Duration
	BodyLimit int
}

type Scanner struct {
	timeout   time.Duration
	bodyLimit int
	variants  []probe.Variant
	paths     []string
}

func New(cfg Config) *Scanner {
	return &Scanner{
		timeout:   cfg.Timeout,
		bodyLimit: cfg.BodyLimit,
		variants:  probe.DefaultVariants(),
		paths:     []string{"/api/tags", "/"},
	}
}

func (s *Scanner) ScanEndpoint(ctx context.Context, endpoint target.Endpoint) []probe.Asset {
	results := make([]probe.Asset, 0, 2)

	for _, variant := range s.variants {
		for _, path := range s.paths {
			res, err := probe.Probe(ctx, probe.Request{
				Host:      endpoint.IP,
				Port:      endpoint.Port,
				Path:      path,
				Timeout:   s.timeout,
				BodyLimit: s.bodyLimit,
				Variant:   variant,
			})
			if err != nil {
				continue
			}

			matched, rules := fingerprint.MatchOllama(path, res.StatusCode, res.Header, res.Body)
			if !matched {
				continue
			}

			results = append(results, probe.Asset{
				IP:          endpoint.IP,
				Port:        endpoint.Port,
				Host:        endpoint.IP,
				Domain:      "",
				Body:        string(res.Body),
				Header:      mapHeaders(res.Header),
				Protocol:    res.Protocol,
				Scheme:      res.Scheme,
				StatusCode:  res.StatusCode,
				Server:      res.Header.Get("Server"),
				Fingerprint: rules,
				MatchedAt:   time.Now().UTC().Format(time.RFC3339),
			})
			// One match per protocol/scheme is enough.
			break
		}
	}

	return results
}

func mapHeaders(h map[string][]string) map[string][]string {
	out := make(map[string][]string, len(h))
	for k, values := range h {
		copied := make([]string, len(values))
		copy(copied, values)
		out[k] = copied
	}
	return out
}
