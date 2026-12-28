package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

var (
	token = os.Getenv("WOL_TOKEN")
	ttl   = time.Duration(envInt("WOL_TTL", 60)) * time.Second
	port  = envInt("WOL_PORT", 8080)

	mu    sync.Mutex
	until time.Time
)

func envInt(k string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil {
		return v
	}
	return def
}

func authed(r *http.Request) bool {
	return token != "" && r.URL.Query().Get("token") == token
}

func poll(w http.ResponseWriter, r *http.Request) {
	if !authed(r) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("0"))
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if time.Now().Before(until) {
		until = time.Time{} // one-shot: clear before answering
		w.Write([]byte("1"))
		return
	}
	w.Write([]byte("0"))
}

func wake(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if !authed(r) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("0"))
		return
	}
	mu.Lock()
	until = time.Now().Add(ttl)
	mu.Unlock()
	w.Write([]byte("ok"))
}

func main() {
	if token == "" {
		log.Fatal("WOL_TOKEN is required")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/poll", poll)
	mux.HandleFunc("/wake", wake)
	addr := ":" + strconv.Itoa(port)
	log.Printf("wol server listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
