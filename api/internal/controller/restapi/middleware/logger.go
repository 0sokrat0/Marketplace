package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/0sokrat0/marketplace/pkg/logger"
)

type statusWriter struct {
	http.ResponseWriter

	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func Logger(l logger.Interface) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(sw, req)

			l.Info(fmt.Sprintf("%s %s", req.Method, req.URL.Path), "status", sw.status, "duration", time.Since(start))
		})
	}
}
