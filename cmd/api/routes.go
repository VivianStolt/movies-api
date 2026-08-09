package main

import (
	"net/http"
)

func (service *service) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/{entity}", listAll(service))
	return mux
}
