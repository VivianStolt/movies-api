package repository

import (
	"context"
	"database/sql"
	"fmt"
	"movies-API/internal/constants"
	"movies-API/internal/models"
	customerrors "movies-API/internal/errors"
	"time"
	"errors"
	"strings"

	"github.com/mattn/go-sqlite3"
)

type ActorRepository struct {
	DB *sql.DB
}

type IActorRepository interface {
	FindByID(ctx context.Context, id string) (models.Actor, error)
	FindByName(ctx context.Context, pagination string, name string) (models.Actor, error)
	FindAll(ctx context.Context) ([]models.Actor, error)
	Create(ctx context.Context, actor models.Actor) (int, error)
	Exists(ctx context.Context, name string, queryValue string) (bool, error)
	Delete(ctx context.Context, id string, force bool) error
	Update(ctx context.Context, id string, actor models.Movie) error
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

func (repository *ActorRepository) BirthdayDuplicate(ctx context.Context, name string,  birthdate string) (bool, error) {
	var count int
	err := repository.DB.QueryRowContext(ctx, constants.CheckActorBirthdayExistsSQL, name, birthdate).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (repository *ActorRepository) FindAll(ctx context.Context, pagination string) ([]models.Actor, error) {

	rows, err := repository.DB.QueryContext(ctx, constants.AllActors+pagination+";")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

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

func (repository *ActorRepository) Create(ctx context.Context, actor models.Actor) (int, error) {
	tx, err := repository.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, constants.CreateActor, actor.Name, actor.BirthDate)
	var sqliteErr sqlite3.Error
	if err != nil {
		
		if errors.As(err, &sqliteErr) && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
			return 0, customerrors.ErrConstraint("Error: actor already exists")
		} else {
			return 0, err
		}
	}

	actorID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(actorID), tx.Commit()
}

func (repository *ActorRepository) FindByID(ctx context.Context, id string) (models.Actor, error) {
	var modelActor models.Actor
	err := repository.DB.QueryRowContext(ctx, constants.FindActorByID, id).Scan(&modelActor.ID, &modelActor.Name, &modelActor.BirthDate)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
		return models.Actor{}, customerrors.ErrNotFound()
		} else {
		return models.Actor{}, err
		}	
	}
		parsedBD, err := time.Parse(time.RFC3339, modelActor.BirthDate)
		if err != nil {
			return models.Actor{}, err
		}
		modelActor.BirthDate = parsedBD.Format(constants.FORMAT)
	return modelActor, nil
}

func (repository *ActorRepository) FindByName(ctx context.Context, name string) (models.Actor, error) {
	var modelActor models.Actor
	err := repository.DB.QueryRowContext(ctx, constants.FindActorByName, name).Scan(&modelActor.ID, &modelActor.Name, &modelActor.BirthDate)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
		return models.Actor{}, customerrors.ErrNotFound()
		} else {
		return models.Actor{}, err
		}	
	}
	return modelActor, nil
	}

func (repository *ActorRepository) Delete(ctx context.Context, id string, force bool) error {

	if force {
		_, err := repository.DB.ExecContext(ctx, constants.DeleteActor, id)
		if err != nil {
			return err
		}
	} else {
		var moviesString sql.NullString
		err := repository.DB.QueryRowContext(ctx, constants.MovieIDsByActor, id).Scan(&moviesString)
		if err != nil {
			return err
		}
		if !moviesString.Valid {
			result, err := repository.DB.ExecContext(ctx, constants.DeleteActor, id)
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
			return fmt.Errorf("Actor has connections with these movies: %s", moviesString.String)
		}
	}
	return nil
}

func (repository *ActorRepository) Update(ctx context.Context, id string, actor models.Actor) error {
	tx, err := repository.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	setParts := make([]string, 0, 3)
	args := make([]any, 0, 4)

	if len(actor.Name) > 0 {
		setParts = append(setParts, "Name = ?")
		args = append(args, actor.Name)
	}
	date, err := time.Parse(constants.FORMAT, actor.BirthDate)
	if err != nil {
		return err
	}
	if time.Now().Compare(date) > 0 {
		setParts = append(setParts, "BirthDate = ?")
		args = append(args, actor.BirthDate)
	}

	if len(setParts) > 0 {
		query := fmt.Sprintf("UPDATE Actor SET %s WHERE id = ?;", strings.Join(setParts, ", "))
		args = append(args, id)
		_, err = tx.ExecContext(ctx, query, args...)
		if err != nil {
			return err
		}
	}

	tx.Commit()

	return nil

}


// func (repository *ActorRepository) Update(ctx context.Context, id string, actor models.Actor) error {
// 	tx, err := repository.DB.BeginTx(ctx, nil)
// 	if err != nil {
// 		return err
// 	}
// 	defer tx.Rollback()

// 	setParts := make([]string, 0, 2)
// 	args := make([]any, 0, 3)

// 	if len(actor.Name) > 0 {
// 		setParts = append(setParts, "name = ?")
// 		args = append(args, actor.Name)
// 	}

// 	if len(actor.BirthDate) > 0{
// 	date, err := time.Parse(constants.FORMAT, actor.BirthDate)
// 	if err != nil {
// 		return err
// 	}

// 	if time.Now().Compare(date) > 0 {
// 		setParts = append(setParts, "birthDate = ?")
// 		args = append(args, actor.BirthDate)
// 	}

// 	}
	
// 	if len(setParts) > 0 {
// 		query := fmt.Sprintf("UPDATE Actor SET %s WHERE id = ?;", strings.Join(setParts, ", "))
// 		args = append(args, id)
// 		_, err = repository.DB.ExecContext(ctx, query, args...)
// 		fmt.Println(query, args)
// 		if err != nil {
// 			return err
// 		}
// 	}

// 	return nil

//}