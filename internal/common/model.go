package common

import "net/http"

type StatusRecorder struct {
	http.ResponseWriter
	StatusCode  int
	InternalErr error
}

func (rec *StatusRecorder) WriteHeader(code int) {
	rec.StatusCode = code
	rec.ResponseWriter.WriteHeader(code)
}
