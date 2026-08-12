package repository

import (
	"context"
	"movies-API/internal/models"
)

type GenreRepository struct {
	db *sql.DB
}

type GenreRepository interface {
	FindByID(ctx context.Context, id string) (*[]models.Genre, error)
}

func (repository *GenreRepository) FindByID(ctx context.Context, id string) (*[]models.Genre, error) {
	query := `SELECT * FROM Genre WHERE id=` + id
	var modelGenre models.Genre
	genre, err := repository.DB.QueryContext(ctx, query).Scan(&modelGenre.ID, &modelGenre.Name)
	if err != nil {
		return nil, err
	}
	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return genre, nil
}

func (repository *GenreRepository) FindAllGenres(ctx context.Context) ([]models.Genre, error) {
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

func (repository *GenreRepository) InsertGenre(ctx context.Context, genre models.Genre) error {
	query := `INSERT INTO Genre name VALUES ?;`

	_, err := repository.DB.ExecContext(ctx, query, genre.Name)
	if err != nil {
		return err
	}
	return nil
}
