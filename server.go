package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func startWebServer(t *Tracker, port int) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(webHTML))
	})
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(t.snapshotState())
	})

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	log.Printf(msgWebStarted, port)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Printf("web server: %v", err)
	}
}
