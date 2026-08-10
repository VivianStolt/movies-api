package repository

import (
	"context"
	"movies-API/internal/models"
)

func (repository *Repository) FindAllGenres(ctx context.Context) ([]models.Genre, error) {
	query := selectAll("Genre")
	rows, err := repository.DB.QueryContext(ctx, query)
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

func (repository *Repository) InsertGenre(ctx context.Context, genre models.Genre) error {
	query := `INSERT INTO Genre name VALUES ?;`

	_, err := repository.DB.ExecContext(ctx, query, genre.Name)
	if err != nil {
		return err
	}
	return nil
}
