package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/aryangupta-au/api-gateway-rate-limiter/internal/metrics"
)

// requestID returns a short random identifier for log correlation.
func requestID() string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "unknown"
	}
	return hex.EncodeToString(buf)
}

// clientIP extracts the client address, honouring the first
// X-Forwarded-For entry when the gateway sits behind a trusted proxy.
func clientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		if ip := strings.TrimSpace(parts[0]); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// withRequestLogging adds a request ID header and structured access logs.
func (s *Server) withRequestLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := s.now()
		id := requestID()
		w.Header().Set("X-Request-Id", id)
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		s.logger.Info("request completed",
			"request_id", id,
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.status,
			"client_ip", clientIP(r),
			"latency_ms", float64(s.now().Sub(start))/float64(time.Millisecond),
		)
	})
}

// requireAdmin guards admin endpoints with the configured admin token.
// When no token is configured (local development) access is allowed but
// logged, so the behaviour is never silent.
func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.AdminToken == "" {
			s.logger.Warn("admin endpoint accessed without ADMIN_TOKEN configured", "path", r.URL.Path)
			next(w, r)
			return
		}
		token := r.Header.Get("X-Admin-Token")
		if token == "" {
			if auth := r.Header.Get("Authorization"); strings.HasPrefix(auth, "Bearer ") {
				token = strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
			}
		}
		if token != s.cfg.AdminToken {
			s.metrics.Observe(metrics.Observation{
				Route: r.URL.Path, StatusCode: http.StatusUnauthorized, Unauthorised: true,
			})
			writeError(w, http.StatusUnauthorized, "unauthorised", "A valid admin token is required.")
			return
		}
		next(w, r)
	}
}
