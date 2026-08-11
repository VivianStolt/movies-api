package service

import (
	"context"
	"fmt"
	"movies-API/internal/models"
	"movies-API/internal/models/repository"
	"net/http"
	"time"
)

func ValidateNewMovie(repository *repository.Repository, ctx context.Context, movie models.Movie) (int, error) {
	if movie.Title == "" {
		return http.StatusBadRequest, fmt.Errorf("Movie name cannot be empty")
	}
	if movie.ReleaseYear <= 1800 && movie.ReleaseYear > time.Now().Year() {
		return http.StatusBadRequest, fmt.Errorf("Release year is required and must be valid")
	}
	if movie.Duration <= 0 {
		return http.StatusBadRequest, fmt.Errorf("Duration is required and must be valid")
	}
	found, err := repository.CheckIfInDB(ctx, movie.Title, "Movie")
	if err != nil {
		return http.StatusBadRequest, err
	}
	if found {
		return http.StatusConflict, fmt.Errorf("Movie already in the database.")
	}

	return 0, nil
}
