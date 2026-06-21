package main

import "net/http"

func main() {
	http.HandleFunc("/ping", statusChecker)
	http.ListenAndServe("localhost:8080", nil)
}

func statusChecker(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(200)
}
