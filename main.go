package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

type RequestLog struct {
	Time    time.Time           `json:"time"`
	Method  string              `json:"method"`
	Path    string              `json:"path"`
	Query   map[string][]string `json:"query"`
	Headers map[string][]string `json:"headers"`
	Body    string              `json:"body"`
}

type RequestStore struct {
	mu       sync.Mutex
	requests []RequestLog
}

func (s *RequestStore) Add(entry RequestLog) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, entry)
}

func (s *RequestStore) All() []RequestLog {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]RequestLog, len(s.requests))
	copy(out, s.requests)
	return out
}

func main() {
	store := &RequestStore{}

	mux := http.NewServeMux()

	mux.HandleFunc("/weather", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			body := readBody(r)
			store.Add(buildLog(r, body))
			writeText(w, http.StatusOK, "Погода ясная. Температура +22°C.")
		case http.MethodGet:
			store.Add(buildLog(r, ""))
			writeText(w, http.StatusOK, "Погода ясная. Температура +22°C.")
		default:
			http.NotFound(w, r)
		}
	})

	mux.HandleFunc("/apartments/search", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		body := readBody(r)
		store.Add(buildLog(r, body))
		writeText(w, http.StatusOK, "Найдено 5 вариантов. Это мок-ответ.")
	})

	mux.HandleFunc("/requests", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		store.Add(buildLog(r, ""))
		writeJSON(w, http.StatusOK, store.All())
	})

	addr := ":" + envOrDefault("PORT", "8080")
	log.Printf("mock-api listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func buildLog(r *http.Request, body string) RequestLog {
	return RequestLog{
		Time:    time.Now().UTC(),
		Method:  r.Method,
		Path:    r.URL.Path,
		Query:   cloneMap(r.URL.Query()),
		Headers: cloneMap(r.Header),
		Body:    body,
	}
}

func cloneMap(src map[string][]string) map[string][]string {
	if src == nil {
		return map[string][]string{}
	}
	dst := make(map[string][]string, len(src))
	for key, values := range src {
		copied := make([]string, len(values))
		copy(copied, values)
		dst[key] = copied
	}
	return dst
}

func readBody(r *http.Request) string {
	if r.Body == nil {
		return ""
	}
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return ""
	}
	return string(body)
}

func writeText(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(payload)
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
