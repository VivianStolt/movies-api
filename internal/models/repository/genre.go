package repository

import (
	"context"
	"movies-API/internal/constants"
	"movies-API/internal/models"
)

func (m *Repository) FindAllGenres(ctx context.Context) ([]models.Genre, error) {
	query, err := selectAll(constants.Genre)
	if err != nil {
		return nil, err
	}
	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	genres := []models.Genre{}
	for rows.Next() {
		m := models.Genre{}
		err := rows.Scan(&m.ID, &m.Name)
		if err != nil {
			return nil, err
		}
		genres = append(genres, m)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return genres, nil
}
