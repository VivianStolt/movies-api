package main

import (
	"encoding/json"
	"net/http"
)

func listAll(service *service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		entity := r.PathValue("entity")
		ctx := r.Context()
		switch entity {
		case "movie":
			movies, err := service.posts.FindAllMovies(ctx)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)

			json.NewEncoder(w).Encode(movies)
		case "actor":
			actors, err := service.posts.FindAllActors(ctx)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)

			json.NewEncoder(w).Encode(actors)
		case "genre":
			genres, err := service.posts.FindAllGenres(ctx)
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
