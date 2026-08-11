package service

import (
	"context"
	"fmt"
	"movies-API/internal/constants"
	"movies-API/internal/models"
	"movies-API/internal/models/repository"
	"net/http"
	"time"
)

func ValidateNewActor(repository *repository.Repository, ctx context.Context, actor models.Actor) (int, error) {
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
