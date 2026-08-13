package service

import (
	"context"
	"encoding/json"
	"fmt"
	"movies-API/internal/models"
	"net/http"
)

func (service *Service) ValidateNewGenre(ctx context.Context, genre models.Genre) (int, error) {
	if genre.Name == "" {
		return http.StatusBadRequest, fmt.Errorf("Genre name cannot be empty")
	}

	found, err := service.Genres.Exists(ctx, genre.Name, "Genre")
	if err != nil {
		return http.StatusBadRequest, err
	}
	if found {
		return http.StatusConflict, fmt.Errorf("Genre already in the database.")
	}

	return 0, nil
}

func (service *Service) FindAllActors() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		actors, err := service.Actors.FindAll(ctx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(actors)
	}
}

// Adds a new entity value to the database.
func (service *Service) CreateActor() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		var newActor models.Actor
		if err := json.NewDecoder(r.Body).Decode(&newActor); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		status, err := service.ValidateNewActor(ctx, newActor)
		if err != nil {
			http.Error(w, err.Error(), status)
			return
		}

		if err := service.Actors.Create(ctx, newActor); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}
}
