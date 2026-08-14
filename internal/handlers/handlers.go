package handlers

import (
	"movies-API/internal/handlers/service"
	"net/http"
)

func Routes(service *service.Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/movie", service.FindAllMovies())
	mux.HandleFunc("GET /api/actor", service.FindAllActors())
	mux.HandleFunc("GET /api/genres", service.FindAllGenres())
	mux.HandleFunc("POST /api/movie", service.CreateMovie())
	mux.HandleFunc("POST /api/actor", service.CreateActor())
	mux.HandleFunc("POST /api/genres", service.CreateGenre())
	mux.HandleFunc("GET /api/genres/{id}", service.FindGenreByID())
	mux.HandleFunc("DELETE /api/genres/{id}", service.DeleteGenre())
	return mux
}
