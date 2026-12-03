package main

import (
	"log"
	"net/http"
	"redditclone/internal/middleware"
)

func main() {
	log.Fatal(http.ListenAndServe(":8080", middleware.WithLog(getMainMux())))
}
