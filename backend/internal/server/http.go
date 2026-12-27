package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
)

func user(r *http.Request) string { return strings.TrimSpace(r.Header.Get("X-Forwarded-User")) }

func sameOrigin(r *http.Request) bool {
	o := r.Header.Get("Origin")
	if o == "" {
		return true
	}
	u, err := url.Parse(o)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") &&
		strings.EqualFold(u.Host, r.Host)
}

func New(build string) http.Handler {
	s := newStore()
	mux := http.NewServeMux()
	// Recheck a failed play handshake without claiming a seat or exposing the board.
	mux.HandleFunc("GET /api/membership", func(w http.ResponseWriter, r *http.Request) {
		s.Lock()
		room := s.members[user(r)]
		s.Unlock()
		if room == nil || room.code != r.URL.Query().Get("code") {
			http.Error(w, missing, http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/{action}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var a Action
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&a) != nil {
			w.WriteHeader(400)
			json.NewEncoder(w).Encode(Failure{invalid})
			return
		}
		code, msg := s.action(user(r), r.PathValue("action"), a)
		if msg != "" {
			w.WriteHeader(409)
			json.NewEncoder(w).Encode(Failure{msg})
			return
		}
		json.NewEncoder(w).Encode(struct{ Code string }{code})
	})
	mux.HandleFunc("GET /play", s.socket)
	mux.HandleFunc("GET /presence", s.socket)
	index := func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(build, "index.html"))
	}
	mux.HandleFunc("GET /{$}", index)
	mux.HandleFunc("GET /room/{code}", index)
	mux.HandleFunc("GET /corporate-design-license.txt", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(build, "corporate-design-license.txt"))
	})
	mux.Handle("GET /_app/", http.FileServer(http.Dir(build)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		if user(r) == "" || len(r.Header.Values("X-Forwarded-User")) != 1 {
			http.Error(w, "Bitte anmelden.", 401)
			return
		}
		if !sameOrigin(r) {
			http.Error(w, "Zugriff verweigert.", 403)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
