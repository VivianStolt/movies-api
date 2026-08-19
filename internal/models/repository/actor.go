package repository

import (
	"context"
	"database/sql"
	"movies-API/internal/constants"
	"movies-API/internal/models"
	"time"
)

type ActorRepository struct {
	DB *sql.DB
}

type IActorRepository interface {
	FindByID(ctx context.Context, id string) (models.Actor, error)
	FindAll(ctx context.Context) ([]models.Actor, error)
	Create(ctx context.Context, actor models.Actor) error
	Exists(ctx context.Context, name string, queryValue string) (bool, error)
	DeleteActor(ctx context.Context, id string) error
}

func NewActorRepository(db *sql.DB) *ActorRepository {
	return &ActorRepository{DB: db}
}

func (repository *ActorRepository) Exists(ctx context.Context, name string, queryValue string) (bool, error) {
	var count int
	err := repository.DB.QueryRowContext(ctx, constants.CheckActorExistsSQL, name).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (repository *ActorRepository) FindAll(ctx context.Context) ([]models.Actor, error) {
	rows, err := repository.DB.QueryContext(ctx, constants.AllActors)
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

		parsedBD, err := time.Parse(time.RFC3339, m.BirthDate)
		if err != nil {
			return nil, err
		}
		m.BirthDate = parsedBD.Format(constants.FORMAT)
		actors = append(actors, m)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return actors, nil
}

func (repository *ActorRepository) Create(ctx context.Context, actor models.Actor) error {
	_, err := repository.DB.ExecContext(ctx, constants.CreateActor, actor.Name, actor.BirthDate)
	if err != nil {
		return err
	}
	return nil
}

func (repository *ActorRepository) FindByID(ctx context.Context, id string) (models.Actor, error) {
	var modelActor models.Actor
	err := repository.DB.QueryRowContext(ctx, constants.FindActorByID, id).Scan(&modelActor.ID, &modelActor.Name, &modelActor.BirthDate)
	if err != nil {
		return models.Actor{}, err
	}
	return modelActor, nil
}

func (repository *ActorRepository) DeleteActor(ctx context.Context, id string) error {
	_, err := repository.DB.ExecContext(ctx, constants.DeleteActor, id)
	if err != nil {
		return err
	}
	return nil
}