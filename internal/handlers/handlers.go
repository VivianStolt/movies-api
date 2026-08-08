package handlers

import (
	"encoding/json"
	"movies-API/internal/models/repository"
	"net/http"
)

func Routes(repository *repository.Repository) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/{entity}", ListAll(repository))
	return mux
}

func ListAll(repository *repository.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		entity := r.PathValue("entity")
		ctx := r.Context()
		switch entity {
		case "movie":
			movies, err := repository.FindAllMovies(ctx)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)

			json.NewEncoder(w).Encode(movies)
		case "actor":
			actors, err := repository.FindAllActors(ctx)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)

			json.NewEncoder(w).Encode(actors)
		case "genre":
			genres, err := repository.FindAllGenres(ctx)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)

			json.NewEncoder(w).Encode(genres)
		default:
			http.Error(w, "Unknown Entity", http.StatusBadRequest)
		}

	}
}
