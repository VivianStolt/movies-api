package handlers

import (
	"movies-API/internal/handlers/service"
	"net/http"
)

func Routes(service *service.Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/movie", service.FindAllMovies())
	mux.HandleFunc("GET /api/actor", service.FindAllActors())
	mux.HandleFunc("GET /api/genre", service.FindAllGenres())
	mux.HandleFunc("POST /api/movie", service.CreateMovie())
	mux.HandleFunc("POST /api/actor", service.CreateActor())
	mux.HandleFunc("POST /api/genre", service.CreateGenre())
	mux.HandleFunc("GET /api/genre/{id}", service.FindGenreByID())
	//mux.HandleFunc("GET /api/movie/{id}/actors", service.FindActorsByMovieID())
	mux.HandleFunc("GET /api/actor/{id}", service.FindActorByID())
	mux.HandleFunc("DELETE /api/actor/{id}", service.DeleteActor())
	return mux
}
