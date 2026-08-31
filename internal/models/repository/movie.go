package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"movies-API/internal/constants"
	customerrors "movies-API/internal/errors"
	"movies-API/internal/models"
	"strconv"
	"strings"
	"time"

	"github.com/mattn/go-sqlite3"
)

type MovieRepository struct {
	DB *sql.DB
}

type IMovieRepository interface {
	FindByID(ctx context.Context, id string) (models.Movie, error)
	FindByGenre(ctx context.Context, genreID string) ([]*models.Movie, error)
	FindByYear(ctx context.Context, releaseYear string) ([]*models.Movie, error)
	FindAll(ctx context.Context) ([]*models.Movie, error)
	Create(ctx context.Context, movie models.Movie) (int, error)
	Exists(ctx context.Context, name string, queryValue string) (bool, error)
	Delete(ctx context.Context, id string, force bool) error
	Update(ctx context.Context, id string, movie models.Movie) error
}

func NewMovieRepository(db *sql.DB) *MovieRepository {
	return &MovieRepository{DB: db}
}

func (repository *MovieRepository) Exists(ctx context.Context, name string, queryValue string) (bool, error) {
	var count int
	err := repository.DB.QueryRowContext(ctx, constants.CheckMovieExistsSQL, name).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (repository *MovieRepository) FindByID(ctx context.Context, id string) (models.Movie, error) {
	if _, err := strconv.Atoi(id); err != nil {
		return models.Movie{}, customerrors.ErrBadRequest("Movie ID must be a valid number.")
	}
	var modelMovie models.Movie
	var genreString sql.NullString
	var actorString sql.NullString
	err := repository.DB.QueryRowContext(ctx, constants.FindMovieByID, id).Scan(&modelMovie.ID, &modelMovie.Title, &modelMovie.ReleaseYear, &modelMovie.Duration, &actorString, &genreString)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.Movie{}, customerrors.ErrNotFound()
		} else {
			return models.Movie{}, err
		}
	}
	modelMovie.GenreIDs = genreString.String
	modelMovie.ActorIDs = actorString.String
	d := time.Duration(modelMovie.Duration) * time.Minute
	modelMovie.DurationStr = fmt.Sprintf("%dh%dm", int(d.Hours()), int(d.Minutes())%60)
	return modelMovie, nil
}

func (repository *MovieRepository) CountAll(ctx context.Context, sqlFilters string, args ...any) (int, error) {
	query := "SELECT COUNT(DISTINCT m.id) FROM Movie m" + sqlFilters + ";"
	var total int
	if err := repository.DB.QueryRowContext(ctx, query, args...).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func (repository *MovieRepository) FindAll(ctx context.Context, sqlFilters string, args ...any) ([]*models.Movie, error) {
	query := constants.AllMovies + sqlFilters + ";"
	rows, err := repository.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	movies := []*models.Movie{}
	for rows.Next() {
		var actorString sql.NullString
		var genreString sql.NullString
		m := &models.Movie{}
		err := rows.Scan(&m.ID, &m.Title, &m.ReleaseYear, &m.Duration, &actorString, &genreString)
		if err != nil {
			return nil, err
		}
		m.GenreIDs = genreString.String
		m.ActorIDs = actorString.String
		d := time.Duration(m.Duration) * time.Minute
		m.DurationStr = fmt.Sprintf("%dh%dm", int(d.Hours()), int(d.Minutes())%60)
		movies = append(movies, m)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return movies, nil
}

func (repository *MovieRepository) Create(ctx context.Context, movie models.Movie) (int, error) {
	tx, err := repository.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}

	defer tx.Rollback()

	repMovie, err := tx.ExecContext(ctx, constants.CreateMovie, movie.Title, movie.ReleaseYear, movie.Duration)
	var sqliteErr sqlite3.Error
	if err != nil {

		if errors.As(err, &sqliteErr) && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
			return 0, customerrors.ErrConstraint("Error: movie already exists")
		} else {
			return 0, err
		}
	}
	movieID, _ := repMovie.LastInsertId()

	if len(movie.Genres) > 0 {
		if err := addGenresToMovie(ctx, movie, int(movieID), tx); err != nil {
			return 0, err
		}
	}

	if len(movie.Actors) > 0 {
		if err := addActorsToMovie(ctx, movie, int(movieID), tx); err != nil {
			return 0, err
		}
	}

	return int(movieID), tx.Commit()
}

func addGenresToMovie(ctx context.Context, movie models.Movie, movieID int, tx *sql.Tx) error {
	valueStrings := make([]string, 0, len(movie.Genres))
	valueArgs := make([]any, 0, len(movie.Genres)*2)

	for _, genre := range movie.Genres {
		genreID, err := findOrCreateGenreID(ctx, tx, genre)
		if err != nil {
			return err
		}
		valueStrings = append(valueStrings, "(?, ?)")
		valueArgs = append(valueArgs, movieID, genreID)
	}

	query := fmt.Sprintf("INSERT INTO Genre_Movie (movie_id, genre_id) VALUES %s",
		strings.Join(valueStrings, ","))

	_, err := tx.ExecContext(ctx, query, valueArgs...)
	if err != nil {
		return customerrors.ErrConstraint("One or more genre IDs are invalid for this movie.")
	}
	return nil
}

func findOrCreateGenreID(ctx context.Context, tx *sql.Tx, genre models.Genre) (int, error) {
	if genre.ID > 0 {
		return genre.ID, nil
	}

	var existing models.Genre
	err := tx.QueryRowContext(ctx, constants.FindGenreByName, genre.Name).Scan(&existing.ID, &existing.Name)
	if err == nil {
		return existing.ID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}

	result, err := tx.ExecContext(ctx, constants.CreateGenre, genre.Name)
	if err != nil {
		return 0, customerrors.ErrConflict("Genre could not be created because the name is invalid or already exists.")
	}
	newID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(newID), nil
}

// ADD ACTORS TO MOVIE
func addActorsToMovie(ctx context.Context, movie models.Movie, movieID int, tx *sql.Tx) error {
	valueStrings := make([]string, 0, len(movie.Actors))
	valueArgs := make([]any, 0, len(movie.Actors)*2)

	for _, actor := range movie.Actors {
		actorID, err := findOrCreateActorID(ctx, tx, actor)
		if err != nil {
			return err
		}
		valueStrings = append(valueStrings, "(?, ?)")
		valueArgs = append(valueArgs, movieID, actorID)
	}

	query := fmt.Sprintf("INSERT INTO Actor_Movie (movie_id, actor_id) VALUES %s",
		strings.Join(valueStrings, ","))

	_, err := tx.ExecContext(ctx, query, valueArgs...)
	if err != nil {
		return customerrors.ErrConstraint("One or more actors IDs are invalid for this movie.")
	}
	return nil
}

func findOrCreateActorID(ctx context.Context, tx *sql.Tx, actor models.Actor) (int, error) {
	if actor.ID > 0 {
		return actor.ID, nil
	}

	var existing models.Actor
	err := tx.QueryRowContext(ctx, constants.FindActorByName, actor.Name).Scan(&existing.ID, &existing.Name, &existing.BirthDate)
	if err == nil {
		return existing.ID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}

	result, err := tx.ExecContext(ctx, constants.CreateActor, actor.Name, actor.BirthDate)
	if err != nil {
		return 0, customerrors.ErrConflict("Actor could not be created because the name is invalid or already exists.")
	}
	newID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(newID), nil
}

func (repository *MovieRepository) Delete(ctx context.Context, id string, force bool) error {
	if _, err := strconv.Atoi(id); err != nil {
		return customerrors.ErrBadRequest("Movie ID must be a valid number.")
	}
	if force {
		result, err := repository.DB.ExecContext(ctx, constants.DeleteMovieByID, id)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return customerrors.ErrNotFound()
		}
	} else {
		var movieTitle sql.NullString
		var genreString sql.NullString
		var actorString sql.NullString
		err := repository.DB.QueryRowContext(ctx, constants.ActorAndGenreIDsByMovie, id).Scan(&movieTitle, &genreString, &actorString)
		if err != nil {
			if err == sql.ErrNoRows {
				return customerrors.ErrNotFound()
			}
			return err
		}
		if !genreString.Valid && !actorString.Valid || genreString.String == "0" && actorString.String == "0" {
			_, err := repository.DB.ExecContext(ctx, constants.DeleteMovieByID, id)
			if err != nil {
				return err
			}
		} else {
			var message strings.Builder
			if genreString.Valid && actorString.Valid {
				message.WriteString(fmt.Sprintf("Cannot delete movie '%s' because it has %s associated genres and %s associated actors", movieTitle.String, genreString.String, actorString.String))
			} else if genreString.Valid {
				message.WriteString(fmt.Sprintf("Cannot delete movie '%s' because it has %s associated genres", movieTitle.String, genreString.String))
			} else if actorString.Valid {
				message.WriteString(fmt.Sprintf("Cannot delete movie '%s' because it has %s associated actors", movieTitle.String, actorString.String))
			}
			return customerrors.ErrBadRequest(message.String())
		}
	}
	return nil
}

func (repository *MovieRepository) Update(ctx context.Context, id string, movie models.Movie) error {
	tx, err := repository.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	setParts := make([]string, 0, 3)
	args := make([]any, 0, 4)

	if len(movie.Title) > 0 {
		setParts = append(setParts, "title = ?")
		args = append(args, movie.Title)
	}
	if movie.ReleaseYear > 0 {
		setParts = append(setParts, "releaseYear = ?")
		args = append(args, movie.ReleaseYear)
	}
	if movie.Duration > 0 {
		setParts = append(setParts, "duration = ?")
		args = append(args, movie.Duration)
	}

	if len(setParts) > 0 {
		query := fmt.Sprintf("UPDATE Movie SET %s WHERE id = ?;", strings.Join(setParts, ", "))
		args = append(args, id)
		_, err = tx.ExecContext(ctx, query, args...)
		if err != nil {
			return err
		}
	}

	if movie.Genres != nil {
		if len(movie.Genres) == 0 {
			_, err := tx.ExecContext(ctx, constants.DeleteGenresFromMovie, id)
			if err != nil {
				return err
			}
		} else {
			_, err := tx.ExecContext(ctx, constants.DeleteGenresFromMovie, id)
			if err != nil {
				return err
			}
			movieID, err := strconv.Atoi(id)
			if err != nil {
				return err
			}
			if err := addGenresToMovie(ctx, movie, movieID, tx); err != nil {
				return err
			}
		}
	}
	if movie.Actors != nil {
		if len(movie.Actors) == 0 {
			_, err := tx.ExecContext(ctx, constants.DeleteActorsFromMovie, id)
			if err != nil {
				return err
			}
		} else {
			_, err := tx.ExecContext(ctx, constants.DeleteActorsFromMovie, id)
			if err != nil {
				return err
			}
			movieID, err := strconv.Atoi(id)
			if err != nil {
				return err
			}
			if err := addActorsToMovie(ctx, movie, movieID, tx); err != nil {
				return err
			}

		}
	}
	return tx.Commit()
}
