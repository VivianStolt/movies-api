package service

import (
	"context"
	"encoding/json"
	"fmt"
	"movies-API/internal/constants"
	"movies-API/internal/models"
	customerrors "movies-API/internal/errors"
	"errors"
	"net/http"
	"time"
	"strings"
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
		pagination, err := pagination(w, r)
		name := r.URL.Query().Get("name")
		
		if name == ""{
		actors, err := service.Actors.FindAll(ctx, pagination)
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
		json.NewEncoder(w).Encode(actors)
		return

		}
		actors, err := service.Actors.FindByName(ctx, name)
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
		json.NewEncoder(w).Encode(actors)
		return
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
		parsedBD, err := time.Parse(time.RFC3339, actor.BirthDate)
		actor.BirthDate = parsedBD.Format(constants.FORMAT)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(actor)
	}
}

// func (service *Service) FindActorByName() http.HandlerFunc {
// 	return func(w http.ResponseWriter, r *http.Request) {
// 		name := r.PathValue("some_actors_name")
// 		ctx := r.Context()
// 		actor, err := service.Actors.FindByName(ctx, name)
// 		var ErrCheck *customerrors.CustomError
		
// 		if err != nil {
// 			if errors.As(err, &ErrCheck) {
// 				http.Error(w, err.Error(), ErrCheck.Status)
// 				return
// 			} else {
// 			http.Error(w, err.Error(), http.StatusBadRequest)
// 			return
// 			}
// 		}

// 		w.Header().Set("Content-Type", "application/json")
// 		w.WriteHeader(http.StatusOK)

// 		json.NewEncoder(w).Encode(actor)
	
// }
//}

func (service *Service) DeleteActor() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		force := r.URL.Query().Get("force") == "true"
		ctx := r.Context()

		if err := service.Actors.DeleteActor(ctx, id, force); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNoContent)

	}
}

func (service *Service) UpdateActor() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var updateActor models.Actor
		if err := json.NewDecoder(r.Body).Decode(&updateActor); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if updateActor.Name != "" && strings.TrimSpace(updateActor.Name) == "" {
			http.Error(w, "Actor name cannot be empty", http.StatusBadRequest)
			return
		}

		ctx := r.Context()
		if err := service.Actors.Update(ctx, id, updateActor); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusAccepted)
	}
}

