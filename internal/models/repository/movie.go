package repository

import (
	"context"
	"movies-API/internal/models"
)

func (repository *Repository) FindAllMovies(ctx context.Context) ([]models.Movie, error) {
	query := selectAll("Movie")
	rows, err := repository.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	movies := []models.Movie{}
	for rows.Next() {
		m := models.Movie{}
		err := rows.Scan(&m.ID, &m.Title, &m.ReleaseYear, &m.Duration)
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

func (repository *Repository) InsertMovie(ctx context.Context, movie models.Movie) error {
	query := `INSERT INTO Movie (name, releaseYear, duration) VALUES (?, ?, ?);`

	_, err := repository.DB.ExecContext(ctx, query, movie.Title, movie.ReleaseYear, movie.Duration)
	if err != nil {
		return err
	}
	return nil
}
