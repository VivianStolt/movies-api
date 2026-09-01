package service

import (
	"context"
	"encoding/json"
	"errors"
	//"fmt"
	customerrors "movies-API/internal/errors"
	"movies-API/internal/models"
	"net/http"
	"strconv"
	"strings"
)

func (service *Service) ValidateNewGenre(ctx context.Context, genre models.Genre) (int, error) {
	genre.Name = strings.TrimSpace(genre.Name)
	if genre.Name == "" {
		return http.StatusBadRequest, customerrors.ErrBadRequest("Genre name cannot be empty")
	}

	found, err := service.Genres.Exists(ctx, genre.Name)
	if err != nil {
		return http.StatusBadRequest, customerrors.ErrBadRequest("Error: Genres.Exists check failed")
	}
	if found {
		return http.StatusConflict, customerrors.ErrConflict("Genre already in the database.")
	}

	return 0, nil
}

func (service *Service) FindAllGenres() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		pagination, err := pagination(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		genres, err := service.Genres.FindAll(ctx, pagination)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := writeResults(w, r, genres, len(genres)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}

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

		id, err := service.Genres.Create(ctx, newGenre)
		if err != nil {
			var customErr *customerrors.CustomError
			if errors.As(err, &customErr) {
				http.Error(w, err.Error(), customErr.Status)
			} else {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}

		created, err := service.Genres.FindByID(ctx, strconv.Itoa(id))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(created)
	}
}

// Finds genre by id.
func (service *Service) FindGenreByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if _, err := strconv.Atoi(id); err != nil {
			http.Error(w, "Genre ID must be a valid number.", http.StatusBadRequest)
			return
		}
		ctx := r.Context()
		genre, err := service.Genres.FindByID(ctx, id)
		var ErrCheck *customerrors.CustomError
		if err != nil {
			if errors.As(err, &ErrCheck) {
				http.Error(w, err.Error(), ErrCheck.Status)
				return
			} else {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(genre)
	}
}

func (service *Service) DeleteGenre() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if _, err := strconv.Atoi(id); err != nil {
			http.Error(w, "Genre ID must be a valid number.", http.StatusBadRequest)
			return
		}
		force := r.URL.Query().Get("force") == "true"
		ctx := r.Context()
		if err := service.Genres.Delete(ctx, id, force); err != nil {
			var customErr *customerrors.CustomError
			if errors.As(err, &customErr) {
				http.Error(w, err.Error(), customErr.Status)
			} else {
				http.Error(w, err.Error(), http.StatusBadRequest)
			}
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func (service *Service) UpdateGenre() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var updateGenre models.Genre
		if err := json.NewDecoder(r.Body).Decode(&updateGenre); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		updateGenre.Name = strings.TrimSpace(updateGenre.Name)
		if updateGenre.Name == "" {
			http.Error(w, "Genre name cannot be empty", http.StatusBadRequest)
			return
		}
		ctx := r.Context()
		if err := service.Genres.Update(ctx, id, updateGenre.Name); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		updated, err := service.Genres.FindByID(ctx, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(updated)
	}
}
