package main

import (
	"encoding/json"
	"net/http"
)

func main() {
	http.HandleFunc("/ping", statusChecker)
	http.ListenAndServe("localhost:8080", nil)
}

func statusChecker(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
