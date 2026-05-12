package middleware

import (
	"net/http"
)

// Wraps ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{w, http.StatusOK}
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

type LoggerMiddleware struct{}

func NewLogger() *LoggerMiddleware {
	return &LoggerMiddleware{}
}
