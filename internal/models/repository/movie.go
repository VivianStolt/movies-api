package repository

import (
	"context"
	"errors"
	"fmt"
	"movies-API/internal/models"
	"movies-API/internal/constants"
	// "strings"

	"github.com/mattn/go-sqlite3"
)

func (repository *Repository) FindAllMovies(ctx context.Context) ([]models.Movie, error) {
	query := constants.MOVIEDATA
	rows, err := repository.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	movies := []models.Movie{}
	for rows.Next() {
		m := models.Movie{}
		var genres string
		err := rows.Scan(&m.ID, &m.Title, &m.ReleaseYear, &m.Duration, &genres)
		if err != nil {
			return nil, err
		}
		var modelGenres []models.Genre{}
		genresID := strings.Split(genres, ",")
		for genreID := range genresID {
			genre := repository.FindByID()
			modelGenres = append(modelGenres, )
		}
		movies = append(movies, m)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return movies, nil
}

func (repository *Repository) InsertMovie(ctx context.Context, movie models.Movie) error {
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
