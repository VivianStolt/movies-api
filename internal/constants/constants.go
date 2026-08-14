package constants

const FORMAT = "2006-01-02"

// -- Movie --

const AllMovies = `SELECT m.*, group_concat(gm.genre_id) 
			FROM Movie m JOIN Genre_Movie gm
			ON m.id=gm.movie_id
			GROUP BY m.id
			ORDER BY id DESC;`

const CheckMovieExistsSQL = "SELECT COUNT(id) FROM Movie WHERE Title = ?;"

// -- Actor --

const AllActors = `SELECT * FROM Actor ORDER BY id DESC;`

const CheckActorExistsSQL = "SELECT COUNT(id) FROM Actor WHERE name = ?;"

// -- Genre --

const AllGenres = `SELECT * FROM Genre ORDER BY id DESC;`

const CheckGenreExistsSQL = "SELECT COUNT(id) FROM Genre WHERE name = ?;"
