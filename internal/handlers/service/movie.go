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
		return http.StatusBadRequest, customerrors.ErrBadRequest("Movie name cannot be empty")
	}
	if movie.ReleaseYear <= 1800 {
		return http.StatusBadRequest, customerrors.ErrBadRequest("Release year is required and must be valid")
	}
	if movie.Duration <= 0 {
		return http.StatusBadRequest, customerrors.ErrBadRequest("Duration is required and must be valid")
	}
	if len(movie.Genres) == 0 {
		return http.StatusBadRequest, customerrors.ErrBadRequest("Please add genres for the movie.")
	}

	return 0, nil
}

func (service *Service) FindMovies() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		filteredQuery, filterArgs, err := buildMovieFilters(r, true)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		countQuery, countArgs, err := buildMovieFilters(r, false)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		total, err := service.Movies.CountAll(ctx, countQuery, countArgs...)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		movies, err := service.Movies.FindAll(ctx, filteredQuery, filterArgs...)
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
		if err := writeResults(w, r, movies, total); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func buildMovieFilters(r *http.Request, includePagination bool) (string, []any, error) {
	var clauses []string
	var args []any

	if actorID := strings.TrimSpace(r.URL.Query().Get("actor")); actorID != "" {
		id, err := strconv.Atoi(actorID)
		if err != nil || id <= 0 {
			return "", nil, fmt.Errorf("actor must be a valid positive integer")
		}
		clauses = append(clauses, " JOIN Actor_Movie am_filter ON m.id = am_filter.movie_id AND am_filter.actor_id = ?")
		args = append(args, id)
	}

	if genreID := strings.TrimSpace(r.URL.Query().Get("genre")); genreID != "" {
		id, err := strconv.Atoi(genreID)
		if err != nil || id <= 0 {
			return "", nil, fmt.Errorf("genre must be a valid positive integer")
		}
		clauses = append(clauses, " JOIN Genre_Movie gm_filter ON m.id = gm_filter.movie_id AND gm_filter.genre_id = ?")
		args = append(args, id)
	}

	if releaseYear := strings.TrimSpace(r.URL.Query().Get("year")); releaseYear != "" {
		year, err := strconv.Atoi(releaseYear)
		if err != nil || year <= 0 {
			return "", nil, fmt.Errorf("year must be a valid positive integer")
		}
		clauses = append(clauses, " WHERE m.releaseYear = ?")
		args = append(args, year)
	}

	if includePagination {
		clauses = append(clauses, constants.GroupMovie)
		p, s, err := parsePaginationArgs(r)
		if err != nil {
			return "", nil, err
		}
		if p != nil || s != nil {
			clauses = append(clauses, " LIMIT ? OFFSET ?")
			args = append(args, *s, (*p)*(*s))
		}
	}

	return strings.Join(clauses, ""), args, nil
}

func parsePaginationArgs(r *http.Request) (*int, *int, error) {
	p := r.URL.Query().Get("page")
	s := r.URL.Query().Get("size")
	if p == "" && s == "" {
		return nil, nil, nil
	}
	if p == "" || s == "" {
		return nil, nil, fmt.Errorf("page and size must be provided together")
	}
	page, err := strconv.Atoi(p)
	if err != nil || page < 0 {
		return nil, nil, fmt.Errorf("page must be a non-negative integer")
	}
	size, err := strconv.Atoi(s)
	if err != nil || size <= 0 || size > 100 {
		return nil, nil, fmt.Errorf("size must be between 1 and 100")
	}
	return &page, &size, nil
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

		minutes, err := time.ParseDuration(newMovie.DurationStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		newMovie.Duration = int(minutes.Minutes())

		status, err := service.ValidateNewMovie(ctx, newMovie)
		if err != nil {
			http.Error(w, err.Error(), status)
			return
		}

		// VALIDATION LOOP FOR GENRES Vivian

		// VALIDATION LOOP FOR ACTORS Joonas

		for _, updatedActor := range newMovie.Actors {

		_, err := service.ValidateNewActor(ctx, updatedActor)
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

		}

		id, err := service.Movies.Create(ctx, newMovie)
		if err != nil {
			var customErr *customerrors.CustomError
			if errors.As(err, &customErr) {
				http.Error(w, err.Error(), customErr.Status)
				return
			} else {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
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
		pagination, err := pagination(r)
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
			http.Error(w, "Actor IDs are empty", http.StatusNotFound)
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
		minutes, err := time.ParseDuration(updateMovie.DurationStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		updateMovie.Duration = int(minutes.Minutes())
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
