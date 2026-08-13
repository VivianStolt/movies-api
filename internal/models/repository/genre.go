package repository

import (
	"context"
	"database/sql"
	"movies-API/internal/constants"
	"movies-API/internal/models"
)

type GenreRepository struct {
	DB *sql.DB
}

type IGenreRepository interface {
	FindByID(ctx context.Context, id string) (models.Genre, error)
	FindAll(ctx context.Context) ([]models.Genre, error)
	Create(ctx context.Context, genre models.Genre) error
	Exists(ctx context.Context, name string, queryValue string) (bool, error)
}

func NewGenreRepository(db *sql.DB) *GenreRepository {
	return &GenreRepository{DB: db}
}

func (repository *GenreRepository) Exists(ctx context.Context, name string, queryValue string) (bool, error) {
	query := constants.CheckGenreExistsSQL

	var count int
	err := repository.DB.QueryRowContext(ctx, query, name).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (repository *GenreRepository) FindByID(ctx context.Context, id string) (models.Genre, error) {
	query := `SELECT * FROM Genre WHERE id=` + id
	var modelGenre models.Genre
	row, err := repository.DB.QueryContext(ctx, query)
	if err != nil {
		return models.Genre{}, err
	}
	if err := row.Scan(&modelGenre.ID, &modelGenre.Name); err != nil {
		return models.Genre{}, err
	}
	err = row.Err()
	if err != nil {
		return models.Genre{}, err
	}
	return modelGenre, nil
}

func (repository *GenreRepository) FindAll(ctx context.Context) ([]models.Genre, error) {
	query := constants.AllGenres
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

func (repository *GenreRepository) Create(ctx context.Context, genre models.Genre) error {
	query := `INSERT INTO Genre name VALUES ?;`

	_, err := repository.DB.ExecContext(ctx, query, genre.Name)
	if err != nil {
		return err
	}
	return nil
}
