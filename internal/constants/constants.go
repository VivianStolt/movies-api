package constants

const FORMAT = "2006-01-02"

// -- Movie --

const AllMovies = `SELECT m.*, group_concat(gm.genre_id)
			FROM Movie m LEFT JOIN Genre_Movie gm
			ON m.id=gm.movie_id
			GROUP BY m.id
			ORDER BY id DESC;`

const MoviesByGenre = `SELECT m.*, GROUP_CONCAT(gm.genre_id)
				FROM Movie m
				JOIN Genre_Movie gm_filter ON m.id = gm_filter.movie_id AND gm_filter.genre_id = ?
				LEFT JOIN Genre_Movie gm ON m.id = gm.movie_id
				GROUP BY m.id;`

const CheckMovieExistsSQL = `SELECT COUNT(id) FROM Movie WHERE title = ?;`

const CreateMovie = `INSERT INTO Movie (title, releaseYear, duration) VALUES (?, ?, ?);`

const FindMovieByID = `SELECT * FROM Movie WHERE id=?`

// -- Actor --

const AllActors = `SELECT * FROM Actor ORDER BY id DESC;`

const CheckActorExistsSQL = `SELECT COUNT(id) FROM Actor WHERE name = ?;`

const CreateActor = `INSERT INTO Actor (name, birthDate) VALUES (?, ?);`

const DeleteActor = `DELETE FROM Actor WHERE id=?;`

const FindActorByID = `SELECT * FROM Actor WHERE id=?;`

// -- Genre --

const AllGenres = `SELECT * FROM Genre ORDER BY id DESC;`

const CheckGenreExistsSQL = `SELECT COUNT(id) FROM Genre WHERE name = ?;`

const CreateGenre = `INSERT INTO Genre (name) VALUES (?);`

const FindGenreByID = `SELECT * FROM Genre WHERE id=?;`

const DeleteGenreByID = `DELETE FROM Genre WHERE id = ?;`

const MovieIDsByGenre = `SELECT group_concat(gm.movie_id)
							FROM Genre g LEFT JOIN Genre_Movie gm
							ON g.id=gm.genre_id
							WHERE g.id = ?
							GROUP BY g.id;`

const UpdateGenreName = `UPDATE Genre SET name=? WHERE id=?;`

// -- Genre_Movie --

const CreateGenreMovieCon = `INSERT INTO Genre_Movie (genre_id, movie_id) VALUES (?, ?);`

// -- Actor_Movie --

const CreateActorMovieCon = `INSERT INTO Actor_Movie (actor_id, movie_id) VALUES (?, ?);`
