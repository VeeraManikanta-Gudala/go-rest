package middlewares

import (
	"fmt"
	"net/http"
	"time"
)

func ResponseTImeMiddlware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("reveived request in response TIme")
		start := time.Now()

		wrappedWriter := &responseWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(wrappedWriter, r)
		duration := time.Since(start)
		fmt.Println("method: %s, URL: %s, Status: %d, Duration: %v \n", r.Method, r.URL, wrappedWriter.status, duration.String())
		// next.ServeHTTP(w, r)
	})
}

//response Writer

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}
