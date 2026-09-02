package service

import (
	"context"
	"encoding/json"
	"errors"
	"movies-API/internal/constants"
	customerrors "movies-API/internal/errors"
	"movies-API/internal/models"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (service *Service) ValidateNewMovie(ctx context.Context, movie models.Movie) error {
	movie.Title = strings.TrimSpace(movie.Title)
	if movie.Title == "" {
		return customerrors.ErrBadRequest("Movie name cannot be empty")
	}
	if movie.ReleaseYear <= 1800 {
		return customerrors.ErrBadRequest("Release year is required and must be valid")
	}
	if movie.Duration <= 0 {
		return customerrors.ErrBadRequest("Duration is required and must be valid")
	}

	return nil
}

func (service *Service) FindMovies() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		filteredQuery, filterArgs, err := buildMovieFilters(r, true)
		if err != nil {
			writeError(w, err)
			return
		}
		countQuery, countArgs, err := buildMovieFilters(r, false)
		if err != nil {
			writeError(w, err)
			return
		}

		total, err := service.Movies.CountAll(ctx, countQuery, countArgs...)
		if err != nil {
			writeError(w, err)
			return
		}

		movies, err := service.Movies.FindAll(ctx, filteredQuery, filterArgs...)
		if err != nil {
			writeError(w, err)
			return
		}
		movies, err = service.parseMovieData(movies, ctx)
		if err != nil {
			writeError(w, err)
			return
		}
		if movies == nil {
			writeError(w, customerrors.ErrBadRequest("No results"))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := writeResults(w, r, movies, total); err != nil {
			writeError(w, err)
		}
	}
}

func buildMovieFilters(r *http.Request, includePagination bool) (string, []any, error) {
	var clauses []string
	var args []any

	if actorID := strings.TrimSpace(r.URL.Query().Get("actor")); actorID != "" {
		id, err := strconv.Atoi(actorID)
		if err != nil || id <= 0 {
			return "", nil, customerrors.ErrBadRequest("actor must be a valid positive integer")
		}
		clauses = append(clauses, " JOIN Actor_Movie am_filter ON m.id = am_filter.movie_id AND am_filter.actor_id = ?")
		args = append(args, id)
	}

	if genreID := strings.TrimSpace(r.URL.Query().Get("genre")); genreID != "" {
		id, err := strconv.Atoi(genreID)
		if err != nil || id <= 0 {
			return "", nil, customerrors.ErrBadRequest("genre must be a valid positive integer")
		}
		clauses = append(clauses, " JOIN Genre_Movie gm_filter ON m.id = gm_filter.movie_id AND gm_filter.genre_id = ?")
		args = append(args, id)
	}

	if releaseYear := strings.TrimSpace(r.URL.Query().Get("year")); releaseYear != "" {
		year, err := strconv.Atoi(releaseYear)
		if err != nil || year <= 0 {
			return "", nil, customerrors.ErrBadRequest("year must be a valid positive integer")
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

// Adds a new entity value to the database.
func (service *Service) CreateMovie() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		var newMovie models.Movie
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&newMovie); err != nil {
			writeError(w, customerrors.ErrBadRequest(err.Error()))
			return
		}
		defer r.Body.Close()
		splitted := strings.Split(strings.TrimSpace(newMovie.DurationStr), " ")
		trimmed := strings.Join(splitted, "")
		minutes, err := time.ParseDuration(trimmed)
		if err != nil {
			writeError(w, customerrors.ErrBadRequest(err.Error()))
			return
		}
		newMovie.Duration = int(minutes.Minutes())

		err = service.ValidateNewMovie(ctx, newMovie)
		if err != nil {
			writeError(w, err)
			return
		}

		for _, genre := range newMovie.Genres {
			if genre.ID > 0 {
				if strings.TrimSpace(genre.Name) != "" {
					writeError(w, customerrors.ErrBadRequest("A genre with an ID cannot contain any other fields"))
					return
				}
				continue
			}
			err = service.ValidateNewGenre(ctx, genre)
			if err != nil {
				var customErr *customerrors.CustomError
				if errors.As(err, &customErr) {
					if customErr.Status == http.StatusConflict {
						continue
					}
					writeError(w, customErr)
					return
				}
				writeError(w, customerrors.ErrBadRequest(err.Error()))
				return
			}
		}

		for _, updatedActor := range newMovie.Actors {
			if updatedActor.ID > 0 {
				if strings.TrimSpace(updatedActor.Name) != "" || updatedActor.BirthDate != "" {
					writeError(w, customerrors.ErrBadRequest("An actor with an ID cannot contain any other fields"))
					return
				}
				continue
			}

			err = service.ValidateNewActor(ctx, updatedActor)
			if err != nil {
				var customErr *customerrors.CustomError
				if errors.As(err, &customErr) {
					if customErr.Status == http.StatusConflict {
						continue
					}
					writeError(w, customErr)
					return
				}
				writeError(w, customerrors.ErrBadRequest(err.Error()))
				return
			}

		}

		id, err := service.Movies.Create(ctx, newMovie)
		if err != nil {
			var customErr *customerrors.CustomError
			if errors.As(err, &customErr) {
				writeError(w, customErr)
				return
			} else {
				writeError(w, err)
				return
			}
		}

		created, err := service.Movies.FindByID(ctx, strconv.Itoa(id))
		if err != nil {
			writeError(w, err)
			return
		}
		movie, err := service.parseMovieData([]*models.Movie{&created}, ctx)
		if err != nil {
			writeError(w, err)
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
			writeError(w, customerrors.ErrBadRequest("Movie ID must be a valid number."))
			return
		}

		ctx := r.Context()
		movie, err := service.Movies.FindByID(ctx, id)
		if err != nil {
			var ErrCheck *customerrors.CustomError
			if errors.As(err, &ErrCheck) {
				writeError(w, ErrCheck)
				return
			}
			writeError(w, customerrors.ErrBadRequest(err.Error()))
			return
		}

		movies := []*models.Movie{&movie}

		movies, err = service.parseMovieData(movies, ctx)
		if err != nil {
			writeError(w, err)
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
			writeError(w, customerrors.ErrBadRequest("Movie ID must be a valid number."))
			return
		}
		force := r.URL.Query().Get("force") == "true"
		ctx := r.Context()
		if err := service.Movies.Delete(ctx, id, force); err != nil {
			var customErr *customerrors.CustomError
			if errors.As(err, &customErr) {
				writeError(w, customErr)
			} else {
				writeError(w, customerrors.ErrBadRequest(err.Error()))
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
		if _, err := strconv.Atoi(id); err != nil {
			writeError(w, customerrors.ErrBadRequest("Movie ID must be a valid number."))
			return
		}

		ctx := r.Context()
		page, size, err := parsePaginationArgs(r)
		if err != nil {
			writeError(w, err)
			return
		}

		movie, err := service.Movies.FindByID(ctx, id)
		if err != nil {
			writeError(w, err)
			return
		}

		allActors, err := service.Actors.FindAll(ctx, "")
		if err != nil {
			writeError(w, err)
			return
		}

		actorMap := make(map[int]models.Actor)
		for _, a := range allActors {
			actorMap[a.ID] = a
		}

		movieActors := []models.Actor{}
		if movie.ActorIDs == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			if err := writeResults(w, r, movieActors, 0); err != nil {
				writeError(w, err)
				return
			}
			return
		}

		actorIDsString := strings.Split(movie.ActorIDs, ",")
		for _, idString := range actorIDsString {
			if idString == "" {
				continue
			}
			actorID, err := strconv.Atoi(idString)
			if err != nil {
				writeError(w, customerrors.ErrBadRequest("Actor ID must be a valid number."))
				return
			}
			if actor, found := actorMap[actorID]; found {
				movieActors = append(movieActors, actor)
			}
		}

		total := len(movieActors)
		if page != nil && size != nil {
			start := (*page) * (*size)
			if start >= len(movieActors) {
				movieActors = nil
			} else {
				end := start + *size
				if end > len(movieActors) {
					end = len(movieActors)
				}
				movieActors = movieActors[start:end]
			}
		}

		movie.Actors = movieActors
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := writeResults(w, r, movie.Actors, total); err != nil {
			writeError(w, err)
			return
		}
	}
}

func (service *Service) UpdateMovie() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var patch struct {
			Title       *string        `json:"Title"`
			ReleaseYear *int           `json:"ReleaseYear"`
			Duration    *string        `json:"Duration"`
			Actors      []models.Actor `json:"Actors"`
			Genres      []models.Genre `json:"Genres"`
		}
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&patch); err != nil {
			writeError(w, customerrors.ErrBadRequest(err.Error()))
			return
		}

		var updateMovie models.Movie
		if patch.Title != nil {
			updateMovie.Title = strings.TrimSpace(*patch.Title)
			if updateMovie.Title == "" {
				writeError(w, customerrors.ErrBadRequest("Movie title cannot be empty"))
				return
			}
		}
		if patch.ReleaseYear != nil {
			if *patch.ReleaseYear <= 0 {
				writeError(w, customerrors.ErrBadRequest("Release year must be a positive number"))
				return
			}
			updateMovie.ReleaseYear = *patch.ReleaseYear
		}
		if patch.Duration != nil {
			splitted := strings.Split(strings.TrimSpace(*patch.Duration), " ")
			trimmed := strings.Join(splitted, "")
			minutes, err := time.ParseDuration(trimmed)
			if err != nil {
				writeError(w, customerrors.ErrBadRequest(err.Error()))
				return
			}
			updateMovie.Duration = int(minutes.Minutes())
			if updateMovie.Duration <= 0 {
				writeError(w, customerrors.ErrBadRequest("Duration must be a positive number"))
				return
			}
		}
		updateMovie.Actors = patch.Actors
		updateMovie.Genres = patch.Genres

		ctx := r.Context()
		for _, genre := range updateMovie.Genres {
			if genre.ID > 0 {
				if strings.TrimSpace(genre.Name) != "" {
					writeError(w, customerrors.ErrBadRequest("A genre with an ID cannot contain any other fields"))
					return
				}
				continue
			}
			err := service.ValidateNewGenre(ctx, genre)
			if err != nil {
				var customErr *customerrors.CustomError
				if errors.As(err, &customErr) {
					if customErr.Status == http.StatusConflict {
						continue
					}
					writeError(w, customErr)
					return
				}
				writeError(w, customerrors.ErrBadRequest(err.Error()))
				return
			}
		}

		for _, updatedActor := range updateMovie.Actors {
			if updatedActor.ID > 0 {
				if strings.TrimSpace(updatedActor.Name) != "" || updatedActor.BirthDate != "" {
					writeError(w, customerrors.ErrBadRequest("An actor with an ID cannot contain any other fields"))
					return
				}
				continue
			}

			err := service.ValidateNewActor(ctx, updatedActor)
			if err != nil {
				var customErr *customerrors.CustomError
				if errors.As(err, &customErr) {
					if customErr.Status == http.StatusConflict {
						continue
					}
					writeError(w, customErr)
					return
				}
				writeError(w, customerrors.ErrBadRequest(err.Error()))
				return
			}

		}

		if err := service.Movies.Update(ctx, id, updateMovie); err != nil {
			writeError(w, err)
			return
		}

		updated, err := service.Movies.FindByID(ctx, id)
		if err != nil {
			writeError(w, err)
			return
		}
		updatedData, err := service.parseMovieData([]*models.Movie{&updated}, ctx)
		if err != nil {
			writeError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(updatedData[0])
	}
}
