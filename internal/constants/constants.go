package constants

const FORMAT = "2006-01-02"

// -- Movie --

const AllMovies = `SELECT m.*, group_concat(gm.genre_id) 
			FROM Movie m JOIN Genre_Movie gm
			ON m.id=gm.movie_id
			GROUP BY m.id
			ORDER BY id DESC;`

<<<<<<< HEAD
const CheckMovieExistsSQL = `SELECT COUNT(id) FROM Movie WHERE title = ?;`

const CreateMovie = `INSERT INTO Movie (title, releaseYear, duration) VALUES (?, ?, ?);`
=======
const CheckMovieExistsSQL = "SELECT COUNT(id) FROM Movie WHERE Title = ?;"
>>>>>>> feature/MovieActorConnections

// -- Actor --

const AllActors = `SELECT * FROM Actor ORDER BY id DESC;`

const CheckActorExistsSQL = `SELECT COUNT(id) FROM Actor WHERE name = ?;`

const CreateActor = `INSERT INTO Actor (name, birthDate) VALUES (?, ?);`

// -- Genre --

const AllGenres = `SELECT * FROM Genre ORDER BY id DESC;`

const CheckGenreExistsSQL = `SELECT COUNT(id) FROM Genre WHERE name = ?;`

const CreateGenre = `INSERT INTO Genre (name) VALUES (?);`

const FindGenreByID = `SELECT * FROM Genre WHERE id=?;`

// -- Genre_Movie --

const CreateGenreMovieCon = `INSERT INTO Genre_Movie (genre_id, movie_id) VALUES (?, ?);`
