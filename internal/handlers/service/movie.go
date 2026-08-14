package service

import (
	"context"
	"encoding/json"
	"fmt"
	"movies-API/internal/models"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (service *Service) ValidateNewMovie(ctx context.Context, movie models.Movie) (int, error) {
	if movie.Title == "" {
		return http.StatusBadRequest, fmt.Errorf("Movie name cannot be empty")
	}
	if movie.ReleaseYear <= 1800 || movie.ReleaseYear > time.Now().Year() {
		return http.StatusBadRequest, fmt.Errorf("Release year is required and must be valid")
	}
	if movie.Duration <= 0 {
		return http.StatusBadRequest, fmt.Errorf("Duration is required and must be valid")
	}
	if len(movie.Genres) <= 0 {
		return http.StatusBadRequest, fmt.Errorf("Please add genres for the movie.")
	}
	found, err := service.Movies.Exists(ctx, movie.Title, "Movie")
	if err != nil {
		return http.StatusBadRequest, err
	}
	if found {
		return http.StatusConflict, fmt.Errorf("Movie already in the database.")
	}

	return 0, nil
}

func (service *Service) FindAllMovies() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		movies, err := service.Movies.FindAll(ctx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		allGenres, err := service.Genres.FindAll(ctx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		genreMap := make(map[int]models.Genre)
		for _, g := range allGenres {
			genreMap[g.ID] = g
		}

		for i := range movies {

			if movies[i].GenreIDs == "" {
				continue
			}

			genreIDsString := strings.Split(movies[i].GenreIDs, ",")
			var movieGenres []models.Genre

			for _, idString := range genreIDsString {
				if idString == "" {
					continue
				}

				genreID, err := strconv.Atoi(idString)
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				if genre, found := genreMap[genreID]; found {
					movieGenres = append(movieGenres, genre)
				}
			}
			movies[i].Genres = movieGenres
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(movies)
	}
}

// Adds a new entity value to the database.
func (service *Service) CreateMovie() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		var newMovie models.Movie
		if err := json.NewDecoder(r.Body).Decode(&newMovie); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		status, err := service.ValidateNewMovie(ctx, newMovie)
		if err != nil {
			http.Error(w, err.Error(), status)
			return
		}

		if err := service.Movies.Create(ctx, newMovie); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
	}
}
