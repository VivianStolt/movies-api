package database

import (
	"database/sql"
)

func CreateDatabase(db *sql.DB) error {
	if err := createTables(db); err != nil {
		return err
	}
	if err := insertDatas(db); err != nil {
		return err
	}
	if err := insertMovieGenreConnections(db); err != nil {
		return err
	}
	if err := insertActorMovieRelationships(db); err != nil {
		return err
	}
	return nil
}

func createTables(db *sql.DB) error {
	if err := createTableMovie(db); err != nil {
		return err
	}
	if err := createTableActor(db); err != nil {
		return err
	}
	if err := createTableGenre(db); err != nil {
		return err
	}
	if err := createTableGenreMovie(db); err != nil {
		return err
	}
	if err := createTableActorMovie(db); err != nil {
		return err
	}

	return nil
}

func createTableMovie(db *sql.DB) error {
	sql := `CREATE TABLE IF NOT EXISTS Movie (
				id INTEGER PRIMARY KEY,
				title TEXT NOT NULL,
				releaseYear INTEGER NOT NULL,
				duration INTEGER NOT NULL,
				UNIQUE(title, releaseYear, duration)
			);`

	_, err := db.Exec(sql)
	return err
}

func createTableActor(db *sql.DB) error {
	sql := `CREATE TABLE IF NOT EXISTS Actor (
				id INTEGER PRIMARY KEY,
				name TEXT NOT NULL UNIQUE,
				birthDate DATE NOT NULL CHECK (birthDate LIKE '____-__-__'),
				UNIQUE(name, birthDate)
			);`

	_, err := db.Exec(sql)
	return err
}

func createTableGenre(db *sql.DB) error {
	sql := `CREATE TABLE IF NOT EXISTS Genre (
				id INTEGER PRIMARY KEY,
				name TEXT NOT NULL UNIQUE
			);`

	_, err := db.Exec(sql)
	return err
}

func createTableGenreMovie(db *sql.DB) error {
	sql := `CREATE TABLE IF NOT EXISTS Genre_Movie (
				genre_id INT NOT NULL,
				movie_id INT NOT NULL,
						PRIMARY KEY (genre_id, movie_id),
						FOREIGN KEY (genre_id) REFERENCES Genre(id) ON DELETE CASCADE,
						FOREIGN KEY (movie_id) REFERENCES Movie(id) ON DELETE CASCADE
			);`

	_, err := db.Exec(sql)
	return err
}

func createTableActorMovie(db *sql.DB) error {
	sql := `CREATE TABLE IF NOT EXISTS Actor_Movie (
				actor_id INT NOT NULL,
				movie_id INT NOT NULL,
						PRIMARY KEY (actor_id, movie_id),
						FOREIGN KEY (actor_id) REFERENCES Actor(id) ON DELETE CASCADE,
						FOREIGN KEY (movie_id) REFERENCES Movie(id) ON DELETE CASCADE
			);`

	_, err := db.Exec(sql)
	return err
}

func insertDatas(db *sql.DB) error {
	if err := insertDataMovies(db); err != nil {
		return err
	}
	if err := insertDataActors(db); err != nil {
		return err
	}
	if err := insertDataGenres(db); err != nil {
		return err
	}
	return nil
}

func insertDataMovies(db *sql.DB) error {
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
			('Fight Club', 1999, 139),
			('The Godfather', 1972, 175),
			('The Prestige', 2006, 130),
			('The Departed', 2006, 151),
			('Mad Max: Fury Road', 2015, 120),
			('La La Land', 2016, 128),
			('No Country for Old Men', 2007, 122),
			('The Social Network', 2010, 120),
			('Django Unchained', 2012, 165),
			('The Grand Budapest Hotel', 2014, 199),
			('Whiplash', 2014, 106);`
	_, err := db.Exec(sql)
	return err
}

func insertDataActors(db *sql.DB) error {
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
			('Natalie Portman', '1981-06-09'),
			('Scarlett Johansson', '1984-11-22'),
			('Robert Downey Jr.', '1965-04-04'),
			('Denzel Washington', '1954-12-28'),
			('Anne Hathaway', '1982-11-12'),
			('Joaquin Phoenix', '1974-10-28'),
			('Emma Stone', '1988-11-06'),
			('Ryan Gosling', '1980-11-12'),
			('Cate Blanchett', '1969-05-14'),
			('Cillian Murphy', '1976-05-25');`
	_, err := db.Exec(sql)
	return err
}

func insertDataGenres(db *sql.DB) error {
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
	_, err := db.Exec(sql)
	return err
}

func insertMovieGenreConnections(db *sql.DB) error {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM Genre_Movie").Scan(&count)
	if err != nil {
		return err
	}

	if count > 0 {
		return nil
	}
	sql := `INSERT OR IGNORE INTO Genre_Movie (movie_id, genre_id) VALUES
		(1, 1), (1, 2),
		(2, 3), (2, 4),
		(3, 5), (3, 6),
		(4, 7), (4, 8),
		(5, 9), (5, 10),
		(6, 1), (6, 2),
		(7, 3), (7, 4),
		(8, 5), (8, 6),
		(9, 7), (9, 8),
		(10, 9), (10, 10),
		(11, 1), (12, 2), (13, 3), (14, 4), (15, 5),
		(16, 6), (17, 7), (18, 8), (19, 9), (20, 10);`

	_, err = db.Exec(sql)
	return err
}

func insertActorMovieRelationships(db *sql.DB) error {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM Actor_Movie").Scan(&count)
	if err != nil {
		return err
	}

	if count > 0 {
		return nil
	}

	sql := `INSERT OR IGNORE INTO Actor_Movie (actor_id, movie_id) VALUES
			(1, 1),
			(2, 2),
			(3, 3),
			(4, 5),
			(5, 6),
			(6, 7),
			(7, 8),
			(8, 9),
			(9, 10),
			(9, 3),
			(10, 4),
			(11, 1),
			(12, 17),
			(13, 11),
			(14, 12),
			(15, 13),
			(16, 14),
			(17, 19),
			(18, 18),
			(19, 16),
			(9, 4);`
	_, err = db.Exec(sql)
	return err
}
