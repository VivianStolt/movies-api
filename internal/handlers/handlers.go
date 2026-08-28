package handlers

import (
	"movies-API/internal/handlers/service"
	"net/http"
)

func handle(mux *http.ServeMux, pattern string, handler http.HandlerFunc) {
    mux.HandleFunc(pattern, handler)
    mux.HandleFunc(pattern+"/{$}", handler)
}

func Routes(service *service.Service) http.Handler {
	mux := http.NewServeMux()
	// --- movies ---
	handle(mux, "GET /api/movies", service.FindMovies())
	handle(mux, "POST /api/movies", service.CreateMovie())
	handle(mux, "GET /api/movies/{id}", service.FindMoviesByID())
	handle(mux, "DELETE /api/movies/{id}", service.DeleteMovie())
	handle(mux, "GET /api/movies/{id}/actors", service.FindActorsByMovieID())
	handle(mux, "PATCH /api/movies/{id}", service.UpdateMovie())
	// --- actors ---
	handle(mux, "GET /api/actors", service.FindAllActors())
	handle(mux, "POST /api/actors", service.CreateActor())
	handle(mux, "GET /api/actors/{id}", service.FindActorByID())
	handle(mux, "DELETE /api/actors/{id}", service.DeleteActor())
	//handle(mux, "PATCH /api/actors/{id}", service.UpdateActor())
	// --- genres ---
	handle(mux, "GET /api/genres", service.FindAllGenres())
	handle(mux, "POST /api/genres", service.CreateGenre())
	handle(mux, "GET /api/genres/{id}", service.FindGenreByID())
	handle(mux, "DELETE /api/genres/{id}", service.DeleteGenre())
	handle(mux, "PATCH /api/genres/{id}", service.UpdateGenre())
	return mux
}

	// mux.HandleFunc("GET /api/movies/", service.FindMovies())
	// mux.HandleFunc("POST /api/movies/", service.CreateMovie())
	// mux.HandleFunc("GET /api/movies/{id}/", service.FindMoviesByID())
	// mux.HandleFunc("DELETE /api/movies/{id}/", service.DeleteMovie())
	// mux.HandleFunc("GET /api/movies/{id}/actors", service.FindActorsByMovieID())
	// mux.HandleFunc("PATCH /api/movies/{id}/", service.UpdateMovie())
	// // --- actors ---
	// mux.HandleFunc("GET /api/actors/", service.FindAllActors())
	// mux.HandleFunc("POST /api/actors/", service.CreateActor())
	// mux.HandleFunc("GET /api/actors/{id}/", service.FindActorByID())
	// mux.HandleFunc("DELETE /api/actors/{id}/", service.DeleteActor())
	// mux.HandleFunc("PATCH /api/actors/{id}/", service.UpdateActor())
	// // --- genres ---
	// mux.HandleFunc("GET /api/genres/", service.FindAllGenres())
	// mux.HandleFunc("POST /api/genres/", service.CreateGenre())
	// mux.HandleFunc("GET /api/genres/{id}/", service.FindGenreByID())
	// mux.HandleFunc("DELETE /api/genres/{id}/", service.DeleteGenre())
	// mux.HandleFunc("PATCH /api/genres/{id}/", service.UpdateGenre())