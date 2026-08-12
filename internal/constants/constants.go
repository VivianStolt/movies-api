package constants

const FORMAT = "2006-01-02"

const MOVIEDATA = `SELECT m.*, group_concat(gm.movie_id) 
			FROM Movie m JOIN Genre_Movie gm
			ON m.id=gm.movie_id
			GROUP BY m.id
			ORDER BY id DESC;`
