package server

import (
	"net/http"
	"strings"
	"unicode"
)

// sanitizeForLogging removes or escapes potentially dangerous characters from user input
// to prevent log injection attacks
func sanitizeForLogging(input string) string {
	// Remove control characters and newlines that could be used for log injection
	var builder strings.Builder
	for _, r := range input {
		if unicode.IsPrint(r) || r == ' ' {
			builder.WriteRune(r)
		} else {
			builder.WriteRune('?')
		}
	}
	result := builder.String()
	// Limit length to prevent log flooding
	if len(result) > 500 {
		result = result[:500] + "..."
	}
	return result
}

// getClientIP safely extracts client IP from request, handling proxies
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (from proxies/load balancers)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// X-Forwarded-For can contain multiple IPs, take the first one
		ips := strings.Split(xff, ",")
		if len(ips) > 0 {
			ip := strings.TrimSpace(ips[0])
			if ip != "" {
				return sanitizeForLogging(ip)
			}
		}
	}
	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return sanitizeForLogging(xri)
	}
	// Fall back to RemoteAddr
	return sanitizeForLogging(r.RemoteAddr)
}

// setSecurityHeaders adds security headers to HTTP responses
func setSecurityHeaders(w http.ResponseWriter) {
	// Prevent clickjacking
	w.Header().Set("X-Frame-Options", "DENY")
	// Prevent MIME type sniffing
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Enable XSS protection
	w.Header().Set("X-XSS-Protection", "1; mode=block")
	// Content Security Policy (restrictive for API)
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'none'; style-src 'none'; img-src 'none'; font-src 'none'; connect-src 'self'")
	// Strict Transport Security (if using HTTPS)
	// w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	// Referrer Policy
	w.Header().Set("Referrer-Policy", "no-referrer")
	// Permissions Policy
	w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
}

// validatePath ensures the request path is safe
func validatePath(path string) bool {
	// Reject paths with control characters or suspicious patterns
	if len(path) > 2048 {
		return false
	}
	for _, r := range path {
		if !unicode.IsPrint(r) && r != '\n' && r != '\r' && r != '\t' {
			return false
		}
	}
	// Reject path traversal attempts
	if strings.Contains(path, "..") {
		return false
	}
	return true
}
