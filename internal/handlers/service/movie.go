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
	if movie.Genres == nil || len(movie.Genres) == 0 {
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

func (service *Service) FindMovies() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		genreID := r.URL.Query().Get("genre")
		releaseYear := r.URL.Query().Get("year")
		var movies []*models.Movie
		var err error
		if len(genreID) > 0 {
			_, err := strconv.Atoi(genreID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
			}
			movies, err = service.Movies.FindByGenre(ctx, genreID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		} else if len(releaseYear) > 0 {
			_, err := strconv.Atoi(releaseYear)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
			}
			movies, err = service.Movies.FindByYear(ctx, releaseYear)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		} else {
			movies, err = service.Movies.FindAll(ctx)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		movies, err = service.parseMovieData(movies, ctx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if movies == nil {
			http.Error(w, "No results", http.StatusBadRequest)
			return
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

func (service *Service) FindMoviesByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		_, err := strconv.Atoi(id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		ctx := r.Context()
		movie, err := service.Movies.FindByID(ctx, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		movies := []*models.Movie{&movie}

		movies, err = service.parseMovieData(movies, ctx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(movies)
	}
}

func (service *Service) DeleteMovie() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		force := r.URL.Query().Get("force") == "true"
		ctx := r.Context()
		if err := service.Movies.Delete(ctx, id, force); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func (service *Service) parseMovieData(movies []*models.Movie, ctx context.Context) ([]*models.Movie, error) {
	allGenres, err := service.Genres.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	allActors, err := service.Actors.FindAll(ctx)
	if err != nil {
		return nil, err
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
				return nil, err
			}
			if genre, found := genreMap[genreID]; found {
				movieGenres = append(movieGenres, genre)
			}
		}
		movies[i].Genres = movieGenres
	}

	actorMap := make(map[int]models.Actor)
	for _, a := range allActors {
		actorMap[a.ID] = a
	}

	for i := range movies {

		if movies[i].ActorIDs == "" {
			continue
		}

		actorIDsString := strings.Split(movies[i].ActorIDs, ",")
		var movieActors []models.Actor

		for _, idString := range actorIDsString {
			if idString == "" {
				continue
			}

			actorID, err := strconv.Atoi(idString)
			if err != nil {
				return nil, err
			}
			if actor, found := actorMap[actorID]; found {
				movieActors = append(movieActors, actor)
			}
		}
		movies[i].Actors = movieActors
	}

	return movies, nil
}

func (service *Service) FindActorsByMovieID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		_, err := strconv.Atoi(id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		ctx := r.Context()
		movie, err := service.Movies.FindByID(ctx, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		//movies := models.Movie{movie}

		//movies, err = service.parseMovieData(movies, ctx)

		allActors, err := service.Actors.FindAll(ctx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		actorMap := make(map[int]models.Actor)
		for _, a := range allActors {
			actorMap[a.ID] = a
		}

		if movie.ActorIDs == "" {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		actorIDsString := strings.Split(movie.ActorIDs, ",")
		var movieActors []models.Actor

		for _, idString := range actorIDsString {
			if idString == "" {
				continue
			}

			actorID, err := strconv.Atoi(idString)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if actor, found := actorMap[actorID]; found {
				movieActors = append(movieActors, actor)
			}
		}
		movie.Actors = movieActors

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(movie.Actors)
	}
}

func (service *Service) UpdateMovie() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var updateMovie models.Movie
		if err := json.NewDecoder(r.Body).Decode(&updateMovie); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		ctx := r.Context()
		if err := service.Movies.Update(ctx, id, updateMovie); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusAccepted)
	}
}
