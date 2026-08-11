package handlers

import (
	"context"
	"fmt"
	"movies-API/internal/constants"
	"movies-API/internal/models"
	"movies-API/internal/models/repository"
	"net/http"
	"time"
)

func validateNewMovie(repository *repository.Repository, ctx context.Context, movie models.Movie) (int, error) {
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

func validateNewActor(repository *repository.Repository, ctx context.Context, actor models.Actor) (int, error) {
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

	found, err := repository.CheckIfInDB(ctx, actor.Name, "Actor")
	if err != nil {
		return http.StatusBadRequest, err
	}
	if found {
		return http.StatusConflict, fmt.Errorf("Actor already in the database.")
	}
	return 0, nil
}

func validateNewGenre(repository *repository.Repository, ctx context.Context, genre models.Genre) (int, error) {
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
