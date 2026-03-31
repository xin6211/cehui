package fingerprint

import (
	"encoding/json"
	"net/http"
	"strings"
)

func MatchOllama(path string, status int, header http.Header, body []byte) (bool, []string) {
	rules := make([]string, 0, 4)
	lowerBody := strings.ToLower(string(body))
	lowerServer := strings.ToLower(header.Get("Server"))

	if strings.Contains(lowerServer, "ollama") {
		rules = append(rules, "server_header_contains_ollama")
	}

	if strings.Contains(lowerBody, "ollama") {
		rules = append(rules, "body_contains_ollama")
	}

	if path == "/api/tags" && status >= 200 && status < 300 {
		if looksLikeTagResponse(body) {
			rules = append(rules, "api_tags_contains_models")
		}
	}

	return len(rules) > 0, deduplicate(rules)
}

func looksLikeTagResponse(body []byte) bool {
	if len(body) == 0 {
		return false
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return false
	}
	_, ok := payload["models"]
	return ok
}

func deduplicate(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	result := make([]string, 0, len(items))
	for _, item := range items {
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		result = append(result, item)
	}
	return result
}
