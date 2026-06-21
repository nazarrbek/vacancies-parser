package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/nazarrbek/vacancies-parser/internal/api"
)

func main() {
	r := chi.NewRouter()
	r.Get("/ping", api.StatusChecker)
	err := http.ListenAndServe("localhost:8080", r)
	if err != nil {
		panic(err)
	}
}
