package handlers

import (
	"movies-API/internal/handlers/service"
	"net/http"
)

func Routes(service *service.Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/movies/", service.FindAllMovies())
	mux.HandleFunc("GET /api/actors/", service.FindAllActors())
	mux.HandleFunc("GET /api/genres/", service.FindAllGenres())
	mux.HandleFunc("POST /api/movies/", service.CreateMovie())
	mux.HandleFunc("POST /api/actors/", service.CreateActor())
	mux.HandleFunc("POST /api/genres/", service.CreateGenre())
	mux.HandleFunc("GET /api/genres/{id}/", service.FindGenreByID())
	mux.HandleFunc("DELETE /api/genres/{id}/", service.DeleteGenre())
	mux.HandleFunc("PATCH /api/genres/{id}/", service.UpdateGenre())
	//mux.HandleFunc("GET /api/movie/{id}/actors", service.FindActorsByMovieID())
	mux.HandleFunc("GET /api/actors/{id}/", service.FindActorByID())
	mux.HandleFunc("DELETE /api/actors/{id}/", service.DeleteActor())
	return mux
}
