package indexing

import (
	"strings"
	"unicode/utf8"
)

const MaxSnippetBytes = 4096

func TruncateUTF8Bytes(s string, maxBytes int) string {
	if maxBytes <= 0 || len(s) == 0 {
		return ""
	}
	if len(s) <= maxBytes {
		return s
	}
	end := maxBytes
	for end > 0 && !utf8.RuneStart(s[end]) {
		end--
	}
	return s[:end]
}

func NormalizeTags(tags []string) []string {
	if len(tags) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(tags))
	out := make([]string, 0, len(tags))
	for _, raw := range tags {
		tag := strings.TrimSpace(raw)
		if tag == "" {
			continue
		}
		if _, exists := seen[tag]; exists {
			continue
		}
		seen[tag] = struct{}{}
		out = append(out, tag)
	}
	return out
}

func IsValidSHA256(hash string) bool {
	if len(hash) != 64 {
		return false
	}
	for i := 0; i < len(hash); i++ {
		c := hash[i]
		isDigit := c >= '0' && c <= '9'
		isLowerHex := c >= 'a' && c <= 'f'
		isUpperHex := c >= 'A' && c <= 'F'
		if !isDigit && !isLowerHex && !isUpperHex {
			return false
		}
	}
	return true
}

func SnippetContainsQueryMatch(snippet, query string) bool {
	q := strings.TrimSpace(query)
	if q == "" || snippet == "" {
		return false
	}
	lowerSnippet := strings.ToLower(snippet)
	for _, token := range strings.Fields(q) {
		lowerToken := strings.ToLower(strings.Trim(token, `"'.,;:!?()[]{}`))
		if lowerToken == "" {
			continue
		}
		if strings.Contains(lowerSnippet, lowerToken) {
			return true
		}
	}
	return false
}
