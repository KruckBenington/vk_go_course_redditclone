package middleware

import (
	"log"
	"net/http"
	"redditclone/internal/common"
	"time"
)

func WithLog(handler http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &common.StatusRecorder{ResponseWriter: w, StatusCode: http.StatusOK}
		handler.ServeHTTP(rec, r)
		if rec.InternalErr != nil {
			log.Printf("ERROR %s %s -> %d (%v): %v", r.Method, r.URL.Path, rec.StatusCode, time.Since(start), rec.InternalErr)
			return
		}

		log.Printf("INFO %s %s -> %d (%v)", r.Method, r.URL.Path, rec.StatusCode, time.Since(start))
	}
}
