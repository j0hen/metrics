package main

import (
	"net/http"

	"github.com/j0hen/metrics/internal/handler"
	"github.com/j0hen/metrics/internal/repository"
)

func main() {
	storage := repository.NewStorage()
	h := handler.NewHandler(storage)
	mux := h.Router()

	err := http.ListenAndServe(`:8080`, mux)
	if err != nil {
		panic(err)
	}
}
