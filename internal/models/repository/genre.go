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
)

type GenreRepository struct {
	DB *sql.DB
}

type IGenreRepository interface {
	FindByID(ctx context.Context, id string) (models.Genre, error)
	FindAll(ctx context.Context) ([]models.Genre, error)
	Create(ctx context.Context, genre models.Genre) (int, error)
	Exists(ctx context.Context, name string, queryValue string) (bool, error)
	Delete(ctx context.Context, id string, force bool) error
	Update(ctx context.Context, id string, name string) error
}

func NewGenreRepository(db *sql.DB) *GenreRepository {
	return &GenreRepository{DB: db}
}

func (repository *GenreRepository) Exists(ctx context.Context, name string) (bool, error) {
	var count int
	err := repository.DB.QueryRowContext(ctx, constants.CheckGenreExistsSQL, name).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (repository *GenreRepository) FindByID(ctx context.Context, id string) (models.Genre, error) {
	if _, err := strconv.Atoi(id); err != nil {
		return models.Genre{}, customerrors.ErrBadRequest("Genre ID must be a valid number.")
	}
	var modelGenre models.Genre
	err := repository.DB.QueryRowContext(ctx, constants.FindGenreByID, id).Scan(&modelGenre.ID, &modelGenre.Name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Genre{}, customerrors.ErrNotFound()
		} else {
			return models.Genre{}, err
		}
	}
	return modelGenre, nil
}

func (repository *GenreRepository) FindAll(ctx context.Context, pagination string) ([]models.Genre, error) {
	rows, err := repository.DB.QueryContext(ctx, constants.AllGenres+pagination+";")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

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

func (repository *GenreRepository) Create(ctx context.Context, genre models.Genre) (int, error) {
	tx, err := repository.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, constants.CreateGenre, genre.Name)
	if err != nil {
		return 0, customerrors.ErrConflict("Genre could not be created because the name is invalid or already exists.")
	}
	genreID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	for _, movie := range genre.Movies {
		if movie.ID <= 0 {
			return 0, customerrors.ErrConstraint("One or more movie IDs are invalid for this genre.")
		}
		if _, err := tx.ExecContext(ctx, constants.CreateGenreMovieCon, genreID, movie.ID); err != nil {
			return 0, customerrors.ErrConstraint("One or more movie IDs are invalid for this genre.")
		}
	}

	return int(genreID), tx.Commit()
}

func (repository *GenreRepository) Delete(ctx context.Context, id string, force bool) error {
	if _, err := strconv.Atoi(id); err != nil {
		return customerrors.ErrBadRequest("Genre ID must be a valid number.")
	}
	if force {
		result, err := repository.DB.ExecContext(ctx, constants.DeleteGenreByID, id)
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
		var genreName sql.NullString
		var moviesString sql.NullString
		err := repository.DB.QueryRowContext(ctx, constants.MovieIDsByGenre, id).Scan(&genreName, &moviesString)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return customerrors.ErrNotFound()
			}
			return err
		}
		if !moviesString.Valid {
			result, err := repository.DB.ExecContext(ctx, constants.DeleteGenreByID, id)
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
			return fmt.Errorf("Cannot delete genre '%s' because it has %s associated movies", genreName.String, moviesString.String)
		}
	}
	return nil
}

func (repository *GenreRepository) Update(ctx context.Context, id string, name string) error {
	_, err := repository.DB.ExecContext(ctx, constants.UpdateGenreName, name, id)
	return err
}
