package service

import (
	"context"
	"encoding/json"

	//"fmt"
	"movies-API/internal/constants"
	customerrors "movies-API/internal/errors"
	"movies-API/internal/models"
	"net/http"
	"strconv"
	//"strings"
	"time"
)

func (service *Service) ValidateNewActor(ctx context.Context, actor models.Actor) error {

	if actor.Name == "" {
		return customerrors.ErrBadRequest("Error: Actor name cannot be empty")
	}

	date, err := time.Parse(constants.FORMAT, actor.BirthDate)
	if err != nil {
		return customerrors.ErrBadRequest("Invalid date format, use YYYY-MM-DD")
	}
	if time.Now().Compare(date) < 0 {
		return customerrors.ErrBadRequest("Date can't be in the future.")
	}

	found, err := service.Actors.BirthdayDuplicate(ctx, actor.Name, actor.BirthDate)
	if err != nil {
		return customerrors.ErrConflict("Actor same name and same birthday already in the database.")
	}

	if found {
		return customerrors.ErrConflict("Actor same name and same birthday already in the database.")
	}
	return nil
}

func (service *Service) FindAllActors() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		pagination, args, err := pagination(r)
		name := r.URL.Query().Get("name")

		if name == "" {
			actors, err := service.Actors.FindAll(ctx, pagination, args...)
			if err != nil {
				writeError(w, err)
				return
			}
			total, err := service.Actors.CountAll(ctx)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			if err := writeResults(w, r, actors, total); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}
		actors, err := service.Actors.FindByName(ctx, name)
		if err != nil {
			writeError(w, err)
			return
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

		err := service.ValidateNewActor(ctx, newActor)
		if err != nil {
			writeError(w, err)
			return
		}

		id, err := service.Actors.Create(ctx, newActor)
		if err != nil {
			writeError(w, err)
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
			writeError(w, err)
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
			writeError(w, err)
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

		// var patchActor struct {
		// 	Name       *string        `json:"Name"`
		// 	BirthDate *string           `json:"BirthDate"`
		// }
		// decoder := json.NewDecoder(r.Body)
		// decoder.DisallowUnknownFields()
		// if err := decoder.Decode(&patchActor); err != nil {
		// 	http.Error(w, err.Error(), http.StatusBadRequest)
		// 	return
		// }

		if err := json.NewDecoder(r.Body).Decode(&updateActor); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		ctx := r.Context()

		err := service.ValidatePatchedActor(ctx, updateActor)
		if err != nil {
			writeError(w, err)
			return
		}

		//updateActor.Name = strings.TrimSpace(*patchActor.Name)

		if err := service.Actors.Update(ctx, id, updateActor); err != nil {
			writeError(w, err)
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

func (service *Service) ValidatePatchedActor(ctx context.Context, actor models.Actor) error {

	
	if len(actor.Name) > 0 {

	if actor.Name == "" {
		return customerrors.ErrBadRequest("Error: Actor name cannot be empty")
	}

	}

	if len(actor.BirthDate) > 0 {

	date, err := time.Parse(constants.FORMAT, actor.BirthDate)
	if err != nil {
		return customerrors.ErrBadRequest("Invalid date format, use YYYY-MM-DD")
	}
	if time.Now().Compare(date) < 0 {
		return customerrors.ErrBadRequest("Date can't be in the future.")
	}

	}

	found, err := service.Actors.BirthdayDuplicate(ctx, actor.Name, actor.BirthDate)
	if err != nil {
		return customerrors.ErrConflict("Actor same name and same birthday already in the database.")
	}

	if found {
		return customerrors.ErrConflict("Actor same name and same birthday already in the database.")
	}
	return nil
}