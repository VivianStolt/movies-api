package service

import (
	"context"
	"encoding/json"
	"fmt"
	"movies-API/internal/constants"
	"movies-API/internal/models"
	"net/http"
	"time"
)

func (service *Service) ValidateNewActor(ctx context.Context, actor models.Actor) (int, error) {
	if actor.Name == "" {
		return http.StatusBadRequest, fmt.Errorf("Actor name cannot be empty")
	}

	date, err := time.Parse(constants.FORMAT, actor.BirthDate)
	if err != nil {
		return http.StatusBadRequest, fmt.Errorf("Invalid date format, use YYYY-MM-DD")
	}
	if time.Now().Compare(date) < 0 {
		return http.StatusBadRequest, fmt.Errorf("Date can't be in the future.")
	}

	found, err := service.Actors.Exists(ctx, actor.Name, "Actor") // <-- checkaa huomenna
	if err != nil {
		return http.StatusBadRequest, err
	}
	if found {
		return http.StatusConflict, fmt.Errorf("Actor already in the database.")
	}
	return 0, nil
}

func (service *Service) FindAllGenres() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		genres, err := service.Genres.FindAll(ctx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(genres)

	}
}

// Adds a new entity value to the database.
func (service *Service) CreateGenre() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		var newGenre models.Genre
		if err := json.NewDecoder(r.Body).Decode(&newGenre); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		status, err := service.ValidateNewGenre(ctx, newGenre)
		if err != nil {
			http.Error(w, err.Error(), status)
			return
		}

		if err := service.Genres.Create(ctx, newGenre); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
	}
}

func (service *Service) FindGenreByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		ctx := r.Context()
		genre, err := service.Genres.FindByID(ctx, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(genre)
	}
}
