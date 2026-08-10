package service

import (
	"context"
	"fmt"
	"movies-API/internal/models"
	"movies-API/internal/models/repository"
	"net/http"
)

func ValidateNewGenre(repository *repository.Repository, ctx context.Context, genre models.Genre) (int, error) {
	if genre.Name == "" {
		return http.StatusBadRequest, fmt.Errorf("Genre name cannot be empty")
	}

	found, err := repository.CheckIfInDB(ctx, genre.Name, "Genre")
	if err != nil {
		return http.StatusBadRequest, err
	}
	if found {
		return http.StatusConflict, fmt.Errorf("Genre already in the database.")
	}

	return 0, nil
}
