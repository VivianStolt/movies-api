package database

import (
	"context"
	"math/rand/v2"
	"movies-API/internal/models/repository"
)

func CreateDatabase(repository *repository.Repository) error {
	if err := createTables(repository); err != nil {
		return err
	}
	if err := insertDatas(repository); err != nil {
		return err
	}
	if err := baseMovieGenreConnections(repository); err != nil {
		return err
	}
	return nil
}

func createTables(repository *repository.Repository) error {
	if err := createTableMovie(repository); err != nil {
		return err
	}
	if err := createTableActor(repository); err != nil {
		return err
	}
	if err := createTableGenre(repository); err != nil {
		return err
	}
	if err := createTableGenreMovie(repository); err != nil {
		return err
	}
	if err := createTableActorMovie(repository); err != nil {
		return err
	}

	return nil
}

func createTableMovie(repository *repository.Repository) error {
	sql := `CREATE TABLE IF NOT EXISTS Movie (
				id INTEGER PRIMARY KEY,
				title TEXT NOT NULL,
				releaseYear INTEGER NOT NULL,
				duration INTEGER NOT NULL,
				UNIQUE(title, releaseYear)
			);`

	_, err := repository.DB.Exec(sql)
	return err
}

func createTableActor(repository *repository.Repository) error {
	sql := `CREATE TABLE IF NOT EXISTS Actor (
				id INTEGER PRIMARY KEY,
				name TEXT NOT NULL UNIQUE,
				birthDate DATE NOT NULL CHECK (birthDate LIKE '____-__-__'),
				UNIQUE(name, birthDate)
			);`

	_, err := repository.DB.Exec(sql)
	return err
}

func createTableGenre(repository *repository.Repository) error {
	sql := `CREATE TABLE IF NOT EXISTS Genre (
				id INTEGER PRIMARY KEY,
				name TEXT NOT NULL UNIQUE
			);`

	_, err := repository.DB.Exec(sql)
	return err
}

func createTableGenreMovie(repository *repository.Repository) error {
	sql := `CREATE TABLE IF NOT EXISTS Genre_Movie (
				genre_id INT NOT NULL,
				movie_id INT NOT NULL,
						PRIMARY KEY (genre_id, movie_id),
						FOREIGN KEY (genre_id) REFERENCES Genre(id),
						FOREIGN KEY (movie_id) REFERENCES Movie(id)
			);`

	_, err := repository.DB.Exec(sql)
	return err
}

func createTableActorMovie(repository *repository.Repository) error {
	sql := `CREATE TABLE IF NOT EXISTS Actor_Movie (
				actor_id INT NOT NULL,
				movie_id INT NOT NULL,
						PRIMARY KEY (actor_id, movie_id),
						FOREIGN KEY (actor_id) REFERENCES Actor(id),
						FOREIGN KEY (movie_id) REFERENCES Movie(id)
			);`

	_, err := repository.DB.Exec(sql)
	return err
}

func insertDatas(repository *repository.Repository) error {
	if err := insertDataMovies(repository); err != nil {
		return err
	}
	if err := insertDataActors(repository); err != nil {
		return err
	}
	if err := insertDataGenres(repository); err != nil {
		return err
	}
	return nil
}

func insertDataMovies(repository *repository.Repository) error {
	sql := `INSERT OR IGNORE INTO Movie (title, releaseYear, duration) VALUES 
			('Inception', 2010, 148),
			('The Shawshank Redemption', 1994, 142),
			('The Dark Knight', 2008, 152),
			('Pulp Fiction', 1994, 154),
			('Forrest Gump', 1994, 142),
			('The Matrix', 1999, 136),
			('Interstellar', 2014, 169),
			('Gladiator', 2000, 155),
			('Parasite', 2019, 132),
			('Whiplash', 2014, 106);`
	_, err := repository.DB.Exec(sql)
	return err
}

func insertDataActors(repository *repository.Repository) error {
	sql := `INSERT OR IGNORE INTO Actor (name, birthDate) VALUES 
			('Leonardo DiCaprio', '1974-11-11'),
			('Morgan Freeman', '1937-06-01'),
			('Christian Bale', '1974-01-30'),
			('Tom Hanks', '1956-07-09'),
			('Keanu Reeves', '1964-09-02'),
			('Matthew McConaughey', '1969-11-04'),
			('Russell Crowe', '1964-04-07'),
			('Song Kang-ho', '1967-01-17'),
			('Miles Teller', '1987-02-20'),
			('Cillian Murphy', '1976-05-25');`
	_, err := repository.DB.Exec(sql)
	return err
}

func insertDataGenres(repository *repository.Repository) error {
	sql := `INSERT OR IGNORE INTO Genre (name) VALUES 
			('Action'),
			('Comedy'),
			('Drama'),
			('Sci-Fi'),
			('Thriller'),
			('Horror'),
			('Romance'),
			('Documentary'),
			('Animation'),
			('Fantasy');`
	_, err := repository.DB.Exec(sql)
	return err
}

func baseMovieGenreConnections(repository *repository.Repository) error {
	ctx := context.Background() // basing the database etc.
	movies, err := repository.FindAllMovies(ctx)
	if err != nil {
		return err
	}
	genres, err := repository.FindAllGenres(ctx)
	if err != nil {
		return err
	}
	lenGenre := len(genres) - 1
	for _, movie := range movies {
		count := rand.IntN(4) + 1
		for i := 0; i < count; i++ {
			if err := repository.AddGenresToMovie(movie.ID, rand.IntN(lenGenre)); err != nil {
				return err
			}
		}
	}
	return nil
}
