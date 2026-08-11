package repository

import (
	"context"
	"database/sql"
)

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

func selectAll(queryValue string) string {
	return `SELECT m.*, group_concat(gm.movie_id) 
			FROM ` + queryValue + ` m JOIN Genre_Movie gm
			ON m.id=gm.movie_id
			GROUP BY m.id
			ORDER BY id DESC;`
}

func (repository *Repository) CheckIfInDB(ctx context.Context, name string, queryValue string) (bool, error) {
	query := `SELECT COUNT(id) FROM ` + queryValue + ` WHERE name = ?;`

	var count int
	err := repository.DB.QueryRowContext(ctx, query, name).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (repository *Repository) AddGenresToMovie(movieID int, genreID int) error {
	sql := `INSERT OR IGNORE INTO Genre_Movie (genre_id, movie_id) VALUES (?, ?);`

	_, err := repository.DB.Exec(sql, movieID, genreID)
	return err
}
