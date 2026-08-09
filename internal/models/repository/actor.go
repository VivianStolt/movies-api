package repository

import (
	"context"
	"movies-API/internal/constants"
	"movies-API/internal/models"
)

func (m *Repository) FindAllActors(ctx context.Context) ([]models.Actor, error) {
	query, err := selectAll(constants.Actor)
	if err != nil {
		return nil, err
	}
	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	actors := []models.Actor{}
	for rows.Next() {
		m := models.Actor{}
		err := rows.Scan(&m.ID, &m.Name, &m.BirthDate)
		if err != nil {
			return nil, err
		}
		actors = append(actors, m)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return actors, nil
}
