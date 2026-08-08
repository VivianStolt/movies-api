package repository

import (
	"context"
	"movies-API/internal/constants"
	"movies-API/internal/models"
)

func (m *Repository) FindAllMovies(ctx context.Context) ([]models.Movie, error) {
	query, err := selectAll(constants.Movie)
	if err != nil {
		return nil, err
	}
	rows, err := m.DB.QueryContext(ctx, query)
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
