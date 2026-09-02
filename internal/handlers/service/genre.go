package service

import (
	"context"
	"encoding/json"

	//"fmt"
	customerrors "movies-API/internal/errors"
	"movies-API/internal/models"
	"net/http"
	"strconv"
	"strings"
)

func (service *Service) ValidateNewGenre(ctx context.Context, genre models.Genre) error {
	genre.Name = strings.TrimSpace(genre.Name)
	if genre.Name == "" {
		return customerrors.ErrBadRequest("Genre name cannot be empty")
	}

	found, err := service.Genres.Exists(ctx, genre.Name)
	if err != nil {
		return customerrors.ErrConflict("Error: Genres.Exists check failed")
	}
	if found {
		return customerrors.ErrConflict("Genre already in the database.")
	}

	return nil
}

func (service *Service) FindAllGenres() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		pagination, args, err := pagination(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		genres, err := service.Genres.FindAll(ctx, pagination, args...)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		total, err := service.Genres.CountAll(ctx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := writeResults(w, r, genres, total); err != nil {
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

		err := service.ValidateNewGenre(ctx, newGenre)
		if err != nil {
			writeError(w, err)
			return
		}

		id, err := service.Genres.Create(ctx, newGenre)
		if err != nil {
			writeError(w, err)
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
		if err != nil {
			writeError(w, err)
			return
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
			writeError(w, err)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func (service *Service) UpdateGenre() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var updateGenre models.Genre
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&updateGenre); err != nil {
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
			writeError(w, err)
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
