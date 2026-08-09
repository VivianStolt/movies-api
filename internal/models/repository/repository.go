package repository

import (
	"database/sql"
	"fmt"
	"movies-API/internal/constants"
)

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

func selectAll(media constants.Media) (string, error) {
	queryValue := ``
	switch media {
	case constants.Movie:
		queryValue = `Movie`
	case constants.Actor:
		queryValue = `Actor`
	case constants.Genre:
		queryValue = `Genre`
	}
	if queryValue == `` {
		return ``, fmt.Errorf("Invalid query value")
	}
	return `SELECT * FROM ` + queryValue + ` ORDER BY id DESC`, nil
}
