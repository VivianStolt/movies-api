package handlers

import (
	"encoding/json"
	"movies-API/internal/handlers/service"
	"movies-API/internal/models"
	"movies-API/internal/models/repository"
	"net/http"
	"strconv"
)

func Routes(repository *repository.Repository) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/{entity}", listAll(repository))
	mux.HandleFunc("POST /api/{entity}", addNew(repository))
	mux.HandleFunc("GET /api/genre/{id}", findGenreByID(repository))
	return mux
}

func findGenreByID(repository *repository.Repository) http.HandleFunc {
	return func(w http.WriteHeader, r http.Request) {
		id := r.PathValue("id")
		ctx := r.Context()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return 
		}
		genre, err := repository.FindByID(ctx, id)

}

// Lists all values for the requested entity type from the database.
func listAll(repository *repository.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		entity := r.PathValue("entity")
		ctx := r.Context()
		switch entity {
		case "movie":
			movies, err := repository.FindAllMovies(ctx)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)

			json.NewEncoder(w).Encode(movies)
		case "actor":
			actors, err := repository.FindAllActors(ctx)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)

			json.NewEncoder(w).Encode(actors)
		case "genre":
			genres, err := repository.FindAllGenres(ctx)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)

			json.NewEncoder(w).Encode(genres)
		default:
			http.Error(w, "Unknown Entity", http.StatusBadRequest)
		}

	}
}

// Adds a new entity value to the database.
func addNew(repository *repository.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		entity := r.PathValue("entity")
		ctx := r.Context()

		switch entity {
		case "movie":
			var newMovie models.Movie
			if err := json.NewDecoder(r.Body).Decode(&newMovie); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			defer r.Body.Close()
			status, err := service.ValidateNewMovie(repository, ctx, newMovie)
			if err != nil {
				http.Error(w, err.Error(), status)
				return
			}

			if err := repository.InsertMovie(ctx, newMovie); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusCreated)
		case "actor":
			var newActor models.Actor
			if err := json.NewDecoder(r.Body).Decode(&newActor); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			defer r.Body.Close()

			status, err := service.ValidateNewActor(repository, ctx, newActor)
			if err != nil {
				http.Error(w, err.Error(), status)
				return
			}

			if err := repository.InsertActor(ctx, newActor); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusCreated)
		case "genre":
			var newGenre models.Genre
			if err := json.NewDecoder(r.Body).Decode(&newGenre); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			defer r.Body.Close()

			status, err := service.ValidateNewGenre(repository, ctx, newGenre)
			if err != nil {
				http.Error(w, err.Error(), status)
				return
			}

			if err := repository.InsertGenre(ctx, newGenre); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusCreated)
		default:
			http.Error(w, "Unknown Entity", http.StatusBadRequest)
		}
	}
}
