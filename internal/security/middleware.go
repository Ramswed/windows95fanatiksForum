package security

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"forum/internal/context"
	"forum/internal/types"
)

func RateLimitMiddleware(rateLimiter *RateLimiter) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			ip := getClientIP(r)

			user := context.GetUserFromContext(r)
			userID := ""
			if user != nil {
				userID = user.ID
			}

			var result *RateLimitResult

			if isAuthEndpoint(r.URL.Path) {
				result = rateLimiter.CheckLoginRateLimit(ip, userID)
			} else {
				ipResult := rateLimiter.CheckIPRateLimit(ip)
				if !ipResult.Allowed {
					result = ipResult
				} else if userID != "" {
					userResult := rateLimiter.CheckUserRateLimit(userID)
					if !userResult.Allowed {
						result = userResult
					} else {
						result = &RateLimitResult{
							Allowed:   true,
							Remaining: min(ipResult.Remaining, userResult.Remaining),
							ResetTime: ipResult.ResetTime,
						}
					}
				} else {
					result = ipResult
				}
			}

			if !result.Allowed {
				handleRateLimitExceeded(w, r, result)
				return
			}

			addRateLimitHeaders(w, result)

			next(w, r)
		}
	}
}

func getClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ips := strings.Split(xff, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}

	ip := r.RemoteAddr
	if colon := strings.LastIndex(ip, ":"); colon != -1 {
		ip = ip[:colon]
	}

	return ip
}

func isAuthEndpoint(path string) bool {
	authEndpoints := []string{
		"/login",
		"/register",
		"/logout",
	}

	for _, endpoint := range authEndpoints {
		if strings.HasPrefix(path, endpoint) {
			return true
		}
	}

	return false
}

func handleRateLimitExceeded(w http.ResponseWriter, r *http.Request, result *RateLimitResult) {
	w.WriteHeader(http.StatusTooManyRequests)

	w.Header().Set("X-RateLimit-Limit", "60")
	w.Header().Set("X-RateLimit-Remaining", "0")
	w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", result.ResetTime.Unix()))

	if result.RetryAfter > 0 {
		w.Header().Set("Retry-After", fmt.Sprintf("%.0f", result.RetryAfter.Seconds()))
	}

	if strings.Contains(r.Header.Get("Accept"), "application/json") {
		w.Header().Set("Content-Type", "application/json")

		errorResponse := types.Response{
			Error: fmt.Sprintf("Rate limit exceeded: %s", result.Reason),
		}

		json.NewEncoder(w).Encode(errorResponse)
		return
	}

	w.Header().Set("Content-Type", "text/html")

	html := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <title>Rate Limit Exceeded</title>
    <style>
        body { font-family: Arial, sans-serif; text-align: center; padding: 50px; }
        .error { color: #e74c3c; }
        .retry { color: #3498db; margin-top: 20px; }
    </style>
</head>
<body>
    <h1 class="error">Rate Limit Exceeded</h1>
    <p>%s</p>
    <p class="retry">Please try again in %v</p>
</body>
</html>`, result.Reason, result.RetryAfter.Round(time.Second))

	w.Write([]byte(html))
}

func addRateLimitHeaders(w http.ResponseWriter, result *RateLimitResult) {
	w.Header().Set("X-RateLimit-Limit", "60")
	w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", result.Remaining))
	w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", result.ResetTime.Unix()))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func DDoSProtectionMiddleware() func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if isSuspiciousRequest(r) {
				http.Error(w, "Request blocked by DDoS protection", http.StatusTooManyRequests)
				return
			}

			if r.ContentLength > 10*1024*1024 {
				http.Error(w, "Request too large", http.StatusRequestEntityTooLarge)
				return
			}

			userAgent := r.Header.Get("User-Agent")
			if isSuspiciousUserAgent(userAgent) {
				http.Error(w, "Request blocked", http.StatusForbidden)
				return
			}

			next(w, r)
		}
	}
}

func isSuspiciousRequest(r *http.Request) bool {
	if len(r.URL.Query()) > 50 {
		return true
	}

	suspiciousHeaders := []string{
		"X-Forwarded-For",
		"X-Real-IP",
		"X-Originating-IP",
		"X-Remote-IP",
		"X-Remote-Addr",
	}

	suspiciousCount := 0
	for _, header := range suspiciousHeaders {
		if r.Header.Get(header) != "" {
			suspiciousCount++
		}
	}

	return suspiciousCount > 2
}

func isSuspiciousUserAgent(userAgent string) bool {
	if userAgent == "" {
		return true
	}

	botPatterns := []string{
		"bot",
		"crawler",
		"spider",
		"scraper",
		"scanner",
		"hack",
		"exploit",
		"sqlmap",
		"nikto",
		"nmap",
	}

	userAgentLower := strings.ToLower(userAgent)
	for _, pattern := range botPatterns {
		if strings.Contains(userAgentLower, pattern) {
			return true
		}
	}

	if len(userAgent) > 500 {
		return true
	}

	return false
}

func SecurityHeadersMiddleware() func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "SAMEORIGIN")
			w.Header().Set("X-XSS-Protection", "1; mode=block")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
			w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

			csp := "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self';"
			w.Header().Set("Content-Security-Policy", csp)

			next(w, r)
		}
	}
}
