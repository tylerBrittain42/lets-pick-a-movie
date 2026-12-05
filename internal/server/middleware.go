package server

import (
	"fmt"
	"net/http"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (rec *statusRecorder) WriteHeader(code int) {
	rec.status = code
	rec.ResponseWriter.WriteHeader(code)
}

func middlewareLogReq(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := statusRecorder{w, http.StatusOK}
		next.ServeHTTP(&rec, r)
		reqInfo := fmt.Sprintf("%s %s status:%d", r.Method, r.URL.RequestURI(), rec.status)
		fmt.Printf("Handled: %s\n", reqInfo)
	})
}
