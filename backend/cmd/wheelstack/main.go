package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
	"wheelstack/internal/server"
)

const defaultStaticDir = "../frontend/build"

func resolveStaticDir(raw string) (string, error) {
	dir := strings.TrimSpace(raw)
	if dir == "" {
		return defaultStaticDir, nil
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", fmt.Errorf("STATIC_DIR %q: %w", dir, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("STATIC_DIR %q is not a directory", dir)
	}
	return dir, nil
}

func main() {
	defaultAddr := "127.0.0.1:8080"
	if v := os.Getenv("SOURCE_ADDRESS"); v != "" {
		defaultAddr = v
	}
	addr := flag.String("source-address", defaultAddr, "HTTP listen address")
	flag.Parse()

	staticDir, err := resolveStaticDir(os.Getenv("STATIC_DIR"))
	if err != nil {
		log.Fatal(err)
	}

	s := http.Server{
		Addr:              *addr,
		Handler:           server.New(staticDir),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(s.ListenAndServe())
}
