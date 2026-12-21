package httpserver

import (
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *statusWriter) WriteHeader(code int) {
	// Informational responses can precede the final status.
	if w.status == 0 && (code >= 200 || code == http.StatusSwitchingProtocols) {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(p)
}

func logRequests(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		response := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(response, r)
		status := response.status
		if status == 0 {
			status = http.StatusOK
		}
		// VersionGate registers method-qualified patterns. Unmatched requests
		// have no pattern, and a slash redirect can contain the actual URL path.
		// Never fall back to a client-supplied path.
		method, path, ok := strings.Cut(r.Pattern, " ")
		if !ok || strings.Contains(method, "/") || !strings.HasPrefix(path, "/") {
			path = "<unmatched>"
		}
		logger.InfoContext(r.Context(), "HTTP request", "method", r.Method,
			"path", path, "status", status, "duration", time.Since(start))
	})
}
