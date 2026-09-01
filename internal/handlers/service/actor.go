package service

import (
	"context"
	"encoding/json"
	"errors"
	//"fmt"
	"movies-API/internal/constants"
	customerrors "movies-API/internal/errors"
	"movies-API/internal/models"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (service *Service) ValidateNewActor(ctx context.Context, actor models.Actor) (int, error) {
	if actor.Name == "" {
		return http.StatusBadRequest, customerrors.ErrBadRequest("Error: Actor name cannot be empty")
	}

	date, err := time.Parse(constants.FORMAT, actor.BirthDate)
	if err != nil {
		return http.StatusBadRequest, customerrors.ErrBadRequest("Invalid date format, use YYYY-MM-DD")
	}
	if time.Now().Compare(date) < 0 {
		return http.StatusBadRequest, customerrors.ErrBadRequest("Date can't be in the future.")
	}

	found, err := service.Actors.BirthdayDuplicate(ctx, actor.Name, actor.BirthDate)
	if err != nil {
		return http.StatusBadRequest, err
	}

	if found {
		return http.StatusConflict, customerrors.ErrConflict("Actor same name and same birthday already in the database.")
	}
	return 0, nil
}

func (service *Service) FindAllActors() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		pagination, err := pagination(r)
		name := r.URL.Query().Get("name")

		if name == "" {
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
		parsedBD, err := time.Parse(time.RFC3339, actors.BirthDate)
		actors.BirthDate = parsedBD.Format(constants.FORMAT)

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

		_, err := service.ValidateNewActor(ctx, newActor)
		if err != nil {
			var ErrCheck *customerrors.CustomError
			if errors.As(err, &ErrCheck) {
				http.Error(w, err.Error(), ErrCheck.Status)
				return
			} else {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}

		id, err := service.Actors.Create(ctx, newActor)
		if err != nil {
			var customErr *customerrors.CustomError
			if errors.As(err, &customErr) {
				http.Error(w, err.Error(), customErr.Status)
			} else {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}

		created, err := service.Actors.FindByID(ctx, strconv.Itoa(id))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(created)
	}
}

func (service *Service) FindActorByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		ctx := r.Context()
		actor, err := service.Actors.FindByID(ctx, id)
		if err != nil {
		var customErr *customerrors.CustomError
			if errors.As(err, &customErr) {
				http.Error(w, err.Error(), customErr.Status)
			} else {
				http.Error(w, err.Error(), http.StatusBadRequest)
			}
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
		force := r.URL.Query().Get("force") == "true"
		ctx := r.Context()

		if err := service.Actors.Delete(ctx, id, force); err != nil {
			var customErr *customerrors.CustomError
			if errors.As(err, &customErr) {
				http.Error(w, err.Error(), customErr.Status)
			} else {
				http.Error(w, err.Error(), http.StatusBadRequest)
			}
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

		status, err := service.ValidateNewActor(ctx, updateActor)
		if err != nil {
			http.Error(w, err.Error(), status)
			return
		}

		if err := service.Actors.Update(ctx, id, updateActor); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		updated, err := service.Actors.FindByID(ctx, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(updated)
	}
}
