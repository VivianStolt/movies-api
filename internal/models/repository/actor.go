package repository

import (
	"context"
	"movies-API/internal/models"
)

type ActorRepository struct {
	db *sql.DB
}

type ActorRepository interface {
	
}

func (repository *Repository) FindAllActors(ctx context.Context) ([]models.Actor, error) {
	query := selectAll("Actor")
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

func (repository *Repository) InsertActor(ctx context.Context, actor models.Actor) error {
	query := `INSERT INTO actor (name, birthDate) VALUES (?, ?);`

	_, err := repository.DB.ExecContext(ctx, query, actor.Name, actor.BirthDate)
	if err != nil {
		return err
	}
	return nil
}
