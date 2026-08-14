package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"movies-API/internal/constants"
	"movies-API/internal/models"

	// "strings"

	"github.com/mattn/go-sqlite3"
)

type MovieRepository struct {
	DB *sql.DB
}

type IMovieRepository interface {
	FindByID(ctx context.Context, id string) (*[]models.Movie, error)
	FindAll(ctx context.Context) ([]models.Movie, error)
	Create(ctx context.Context, movie models.Movie) error
	Exists(ctx context.Context, name string, queryValue string) (bool, error)
}

func NewMovieRepository(db *sql.DB) *MovieRepository {
	return &MovieRepository{DB: db}
}

func (repository *MovieRepository) Exists(ctx context.Context, name string, queryValue string) (bool, error) {
	query := constants.CheckMovieExistsSQL

	var count int
	err := repository.DB.QueryRowContext(ctx, query, name).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (repository *MovieRepository) FindAll(ctx context.Context) ([]*models.Movie, error) {
	query := constants.AllMovies
	rows, err := repository.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	movies := []*models.Movie{}
	for rows.Next() {
		m := &models.Movie{}
		err := rows.Scan(&m.ID, &m.Title, &m.ReleaseYear, &m.Duration, &m.GenreIDs)
		if err != nil {
			return nil, err
		}
		movies = append(movies, m)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return movies, nil
}

func (repository *MovieRepository) Create(ctx context.Context, movie models.Movie) error {
	query := `INSERT INTO Movie (name, releaseYear, duration) VALUES (?, ?, ?);`
	tx, err := repository.DB.BeginTx(ctx, nil) //lowkey the same as ctx, but this makes sure that all the genres in the list are correct before starting to insert them, otherwise the movie gets created in the next coming lines and then we find out some genres are fucked up
	if err != nil {
		return err
	}

	defer tx.Rollback()

	repMovie, err := tx.ExecContext(ctx, query, movie.Title, movie.ReleaseYear, movie.Duration)
	if err != nil {
		return err
	}
	movieID, _ := repMovie.LastInsertId()

	queryMovieGenres := `INSERT INTO Genre_Movie (genre_id, movie_id) VALUES (?, ?);`
	for _, genre := range movie.Genres {

		_, err := tx.Exec(queryMovieGenres, movieID, genre.ID)
		if err != nil {
			var sqliteErr sqlite3.Error
			if errors.As(err, &sqliteErr) && sqliteErr.ExtendedCode == sqlite3.ErrConstraintForeignKey {
				return fmt.Errorf("Non existing (genreID=%d)", genre.ID, err)
			}
			return fmt.Errorf("Insert movie_genre (movie=%d, genre=%d)", movieID, genre.ID, err)
		}
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("Transaction movie create commit: %w", err)
	}

	return nil
}

func (repository *MovieRepository) FindByID(ctx context.Context, id string) (models.Movie, error) {
	query := `SELECT * FROM Movie WHERE id=` + id
	var modelMovie models.Movie
	row, err := repository.DB.QueryContext(ctx, query)
	if err != nil {
		return models.Movie{}, err
	}
	if err := row.Scan(&modelMovie.ID, &modelMovie.Title); err != nil {
		return models.Movie{}, err
	}
	err = row.Err()
	if err != nil {
		return models.Movie{}, err
	}
	return modelMovie, nil
}