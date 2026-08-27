package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"movies-API/internal/constants"
	customerrors "movies-API/internal/errors"
	"movies-API/internal/models"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (service *Service) ValidateNewMovie(ctx context.Context, movie models.Movie) (int, error) {
	movie.Title = strings.TrimSpace(movie.Title)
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
	for _, genre := range movie.Genres {
		if genre.ID <= 0 {
			return http.StatusBadRequest, fmt.Errorf("Each movie genre must include a valid ID")
		}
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
		var sqlFilters strings.Builder
		actorID, err := findByActorID(w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		genreID, err := findByGenre(w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		releaseYear, err := findByYear(w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		pagination, err := pagination(w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		sqlFilters.WriteString(actorID + genreID + releaseYear + constants.GroupMovie + pagination)

		movies, err := service.Movies.FindAll(ctx, sqlFilters.String())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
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
		if err := writeResults(w, r, movies); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func findByActorID(w http.ResponseWriter, r *http.Request) (string, error) {
	actorID := strings.TrimSpace(r.URL.Query().Get("actor"))
	actorFilter := ""
	if actorID != "" {
		id, err := strconv.Atoi(actorID)
		if err != nil || id <= 0 {
			return "", fmt.Errorf("actor must be a valid positive integer")
		}
		actorFilter = fmt.Sprintf(" JOIN Actor_Movie am_filter ON m.id = am_filter.movie_id AND am_filter.actor_id =%d", id)
	}
	return actorFilter, nil
}

func findByGenre(w http.ResponseWriter, r *http.Request) (string, error) {
	genreID := strings.TrimSpace(r.URL.Query().Get("genre"))
	genreFilter := ""
	if genreID != "" {
		id, err := strconv.Atoi(genreID)
		if err != nil || id <= 0 {
			return "", fmt.Errorf("genre must be a valid positive integer")
		}
		genreFilter = fmt.Sprintf(" JOIN Genre_Movie gm_filter ON m.id = gm_filter.movie_id AND gm_filter.genre_id =%d", id)
	}
	return genreFilter, nil
}

func findByYear(w http.ResponseWriter, r *http.Request) (string, error) {
	releaseYear := strings.TrimSpace(r.URL.Query().Get("year"))
	yearFilter := ""
	if releaseYear != "" {
		year, err := strconv.Atoi(releaseYear)
		if err != nil || year <= 0 {
			return "", fmt.Errorf("year must be a valid positive integer")
		}
		yearFilter = fmt.Sprintf(" WHERE m.releaseYear=%d", year)
	}
	return yearFilter, nil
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

		id, err := service.Movies.Create(ctx, newMovie)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		created, err := service.Movies.FindByID(ctx, strconv.Itoa(id))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		movie, err := service.parseMovieData([]*models.Movie{&created}, ctx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(movie[0])
	}
}

func (service *Service) FindMoviesByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if _, err := strconv.Atoi(id); err != nil {
			http.Error(w, "Movie ID must be a valid number.", http.StatusBadRequest)
			return
		}

		ctx := r.Context()
		movie, err := service.Movies.FindByID(ctx, id)
		if err != nil {
			var ErrCheck *customerrors.CustomError
			if errors.As(err, &ErrCheck) {
				http.Error(w, err.Error(), ErrCheck.Status)
				return
			}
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
		if _, err := strconv.Atoi(id); err != nil {
			http.Error(w, "Movie ID must be a valid number.", http.StatusBadRequest)
			return
		}
		force := r.URL.Query().Get("force") == "true"
		ctx := r.Context()
		if err := service.Movies.Delete(ctx, id, force); err != nil {
			var customErr *customerrors.CustomError
			if errors.As(err, &customErr) {
				http.Error(w, err.Error(), customErr.Status)
			} else {
				http.Error(w, err.Error(), http.StatusBadRequest)
			}
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func (service *Service) parseMovieData(movies []*models.Movie, ctx context.Context) ([]*models.Movie, error) {
	allGenres, err := service.Genres.FindAll(ctx, "")
	if err != nil {
		return nil, err
	}

	allActors, err := service.Actors.FindAll(ctx, "")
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
		pagination, err := pagination(w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		movie, err := service.Movies.FindByID(ctx, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		//movies := models.Movie{movie}

		//movies, err = service.parseMovieData(movies, ctx)

		allActors, err := service.Actors.FindAll(ctx, pagination)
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
		if updateMovie.Title != "" && strings.TrimSpace(updateMovie.Title) == "" {
			http.Error(w, "Movie title cannot be empty", http.StatusBadRequest)
			return
		}
		if updateMovie.Duration < 0 {
			http.Error(w, "Duration must be a positive number", http.StatusBadRequest)
			return
		}
		if updateMovie.ReleaseYear < 0 {
			http.Error(w, "Release year must be a positive number", http.StatusBadRequest)
			return
		}
		if len(updateMovie.Genres) > 0 {
			for _, genre := range updateMovie.Genres {
				if genre.ID <= 0 {
					http.Error(w, "Each movie genre must include a valid ID", http.StatusBadRequest)
					return
				}
			}
		}
		ctx := r.Context()
		if err := service.Movies.Update(ctx, id, updateMovie); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		updated, err := service.Movies.FindByID(ctx, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		updatedData, err := service.parseMovieData([]*models.Movie{&updated}, ctx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(updatedData[0])
	}
}
