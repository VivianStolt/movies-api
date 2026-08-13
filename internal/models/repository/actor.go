package repository

import (
	"context"
	"database/sql"
	"movies-API/internal/constants"
	"movies-API/internal/models"
)

type ActorRepository struct {
	DB *sql.DB
}

type IActorRepository interface {
	FindByID(ctx context.Context, id string) (*[]models.Actor, error)
	FindAll(ctx context.Context) ([]models.Actor, error)
	Create(ctx context.Context, actor models.Actor) error
	Exists(ctx context.Context, name string, queryValue string) (bool, error)
}

func NewActorRepository(db *sql.DB) *ActorRepository {
	return &ActorRepository{DB: db}
}

func (repository *ActorRepository) Exists(ctx context.Context, name string, queryValue string) (bool, error) {
	query := constants.CheckActorExistsSQL

	var count int
	err := repository.DB.QueryRowContext(ctx, query, name).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (repository *ActorRepository) FindAll(ctx context.Context) ([]models.Actor, error) {
	query := constants.AllActors
	rows, err := repository.DB.QueryContext(ctx, query)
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

func (repository *ActorRepository) Create(ctx context.Context, actor models.Actor) error {
	query := `INSERT INTO actor (name, birthDate) VALUES (?, ?);`

	_, err := repository.DB.ExecContext(ctx, query, actor.Name, actor.BirthDate)
	if err != nil {
		return err
	}
	return nil
}
