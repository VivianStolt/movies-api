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

	found, err := service.Actors.Exists(ctx, actor.Name, "Actor") 
	if err != nil {
		return http.StatusBadRequest, err
	}
	if found {
		return http.StatusConflict, fmt.Errorf("Actor already in the database.")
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

func (service *Service) FindActorByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		ctx := r.Context()
		actor, err := service.Actors.FindByID(ctx, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(actor)
	}
}

func (service *Service) DeleteActor() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		ctx := r.Context()

		//validation goes here
			//if force==true, delete
			//does the Actor have relationships? if so no delete

		err := service.Actors.DeleteActor(ctx, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNoContent)

		//http.StatusNoContent should be enough information
		//json.NewEncoder(w).Encode(actor)
	}
}

