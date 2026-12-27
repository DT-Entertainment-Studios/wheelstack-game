package main

import (
	"flag"
	"log"
	"net/http"
	"time"
	"wheelstack/internal/server"
)

func main() {
	addr := flag.String("source-address", "127.0.0.1:8080", "HTTP listen address")
	flag.Parse()

	s := http.Server{
		Addr:              *addr,
		Handler:           server.New("../frontend/build"),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(s.ListenAndServe())
}
