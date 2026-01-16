package logger

import (
	"regexp"
	"strings"
)

// SensitiveDataSanitizer sanitizes sensitive data from log messages
type SensitiveDataSanitizer struct {
	patterns []sanitizePattern
}

type sanitizePattern struct {
	regex       *regexp.Regexp
	replacement string
}

// NewSanitizer creates a new sanitizer with default patterns
func NewSanitizer() *SensitiveDataSanitizer {
	return &SensitiveDataSanitizer{
		patterns: []sanitizePattern{
			// Password patterns
			{
				regex:       regexp.MustCompile(`(?i)(password["\s:=]+)([^,\s"}\]]+)`),
				replacement: `${1}[REDACTED]`,
			},
			{
				regex:       regexp.MustCompile(`(?i)(pwd["\s:=]+)([^,\s"}\]]+)`),
				replacement: `${1}[REDACTED]`,
			},
			{
				regex:       regexp.MustCompile(`(?i)(password_hash["\s:=]+)([^,\s"}\]]+)`),
				replacement: `${1}[REDACTED]`,
			},
			// Bearer token patterns
			{
				regex:       regexp.MustCompile(`(?i)(bearer\s+)([a-zA-Z0-9\-._~+/]+=*)`),
				replacement: `${1}[REDACTED]`,
			},
			// JWT token patterns (looks like xxx.yyy.zzz)
			{
				regex:       regexp.MustCompile(`(?i)(token["\s:=]+)([a-zA-Z0-9\-._~+/]+\.[a-zA-Z0-9\-._~+/]+\.[a-zA-Z0-9\-._~+/]+=*)`),
				replacement: `${1}[REDACTED]`,
			},
			// Authorization header
			{
				regex:       regexp.MustCompile(`(?i)(authorization["\s:=]+)([^,\s"}\]]+)`),
				replacement: `${1}[REDACTED]`,
			},
			// Phone number patterns (must start with + or contain parentheses or be explicitly labeled)
			{
				regex:       regexp.MustCompile(`\+\d{1,4}[\s\-.]?\(?\d{1,4}\)?[\s\-.]?\d{1,4}[\s\-.]?\d{1,9}`),
				replacement: `[PHONE_REDACTED]`,
			},
			{
				regex:       regexp.MustCompile(`\(\d{3}\)[\s\-.]?\d{3}[\s\-.]?\d{4}`),
				replacement: `[PHONE_REDACTED]`,
			},
			{
				regex:       regexp.MustCompile(`(?i)(phone[_\-]?number["\s:=]+)([^,\s"}\]]+)`),
				replacement: `${1}[REDACTED]`,
			},
			// Credit card patterns (must have consistent separators)
			{
				regex:       regexp.MustCompile(`\b(?:\d{4}[\s\-]){3}\d{4}\b`),
				replacement: `[CARD_REDACTED]`,
			},
			{
				regex:       regexp.MustCompile(`(?i)(card[_\-]?number["\s:=]+)([^,\s"}\]]+)`),
				replacement: `${1}[REDACTED]`,
			},
			// API key patterns
			{
				regex:       regexp.MustCompile(`(?i)(api[_\-]?key["\s:=]+)([^,\s"}\]]+)`),
				replacement: `${1}[REDACTED]`,
			},
			{
				regex:       regexp.MustCompile(`(?i)(secret["\s:=]+)([^,\s"}\]]+)`),
				replacement: `${1}[REDACTED]`,
			},
		},
	}
}

// Sanitize applies all patterns to sanitize the input string
func (s *SensitiveDataSanitizer) Sanitize(input string) string {
	result := input
	for _, pattern := range s.patterns {
		result = pattern.regex.ReplaceAllString(result, pattern.replacement)
	}
	return result
}

// SanitizeMap sanitizes values in a map (recursive for nested maps)
func (s *SensitiveDataSanitizer) SanitizeMap(data map[string]interface{}) map[string]interface{} {
	sanitized := make(map[string]interface{})
	
	sensitiveKeys := map[string]bool{
		"password":      true,
		"password_hash": true,
		"token":         true,
		"authorization": true,
		"api_key":       true,
		"secret":        true,
		"phone":         true,
		"phone_number":  true,
		"credit_card":   true,
		"card_number":   true,
	}
	
	for key, value := range data {
		lowerKey := strings.ToLower(key)
		
		// Check if key is sensitive
		if sensitiveKeys[lowerKey] {
			sanitized[key] = "[REDACTED]"
			continue
		}
		
		// Recursively sanitize nested maps
		switch v := value.(type) {
		case map[string]interface{}:
			sanitized[key] = s.SanitizeMap(v)
		case string:
			sanitized[key] = s.Sanitize(v)
		default:
			sanitized[key] = value
		}
	}
	
	return sanitized
}
