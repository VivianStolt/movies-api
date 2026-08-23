package constants

const FORMAT = "2006-01-02"

// -- Movie --

const AllMovies = `SELECT m.*, group_concat(distinct am.actor_id), group_concat(distinct gm.genre_id)
					FROM Movie m
					LEFT JOIN Actor_Movie am
					ON m.id=am.movie_id
					LEFT JOIN Genre_Movie gm
					ON m.id=gm.movie_id
					GROUP BY m.id
					ORDER BY id DESC;`

const MoviesByGenre = `SELECT m.*, GROUP_CONCAT(distinct gm.genre_id), GROUP_CONCAT(distinct am.actor_id)
						FROM Movie m
						JOIN Genre_Movie gm_filter ON m.id = gm_filter.movie_id AND gm_filter.genre_id = ?
						LEFT JOIN Genre_Movie gm ON m.id = gm.movie_id
						LEFT JOIN Actor_Movie am ON m.id = am.movie_id
						GROUP BY m.id;`

const CheckMovieExistsSQL = `SELECT COUNT(id) FROM Movie WHERE title = ?;`

const CreateMovie = `INSERT INTO Movie (title, releaseYear, duration) VALUES (?, ?, ?);`

const FindMovieByID = `SELECT m.*, group_concat(distinct am.actor_id), group_concat(distinct gm.genre_id)
						FROM Movie m
						LEFT JOIN Actor_Movie am ON m.id=am.movie_id
						LEFT JOIN Genre_Movie gm ON m.id=gm.movie_id
						WHERE m.id=?
						GROUP BY m.id
						ORDER BY id DESC;`

const DeleteMovieByID = `DELETE FROM Movie WHERE id = ?;`

const ActorAndGenreIDsByMovie = `SELECT m.title, COUNT(distinct gm.genre_id), COUNT(distinct am.actor_id)
									FROM Movie m 
									LEFT JOIN Genre_Movie gm ON m.id=gm.movie_id
									LEFT JOIN Actor_Movie am ON m.id=am.movie_id
									WHERE m.id=?
									GROUP BY m.id;`

const MoviesByYear = `SELECT m.*, group_concat(distinct gm.genre_id), group_concat(distinct am.actor_id)
						FROM Movie m
						LEFT JOIN Genre_Movie gm ON m.id=gm.movie_id
						LEFT JOIN Actor_Movie am ON m.id=am.movie_id
						WHERE m.releaseYear=? 
						GROUP BY m.id
						ORDER BY id DESC;`

// -- Actor --

const AllActors = `SELECT * FROM Actor ORDER BY id DESC;`

const CheckActorExistsSQL = `SELECT COUNT(id) FROM Actor WHERE name = ?;`

const CreateActor = `INSERT INTO Actor (name, birthDate) VALUES (?, ?);`

const DeleteActor = `DELETE FROM Actor WHERE id=?;`

const FindActorByID = `SELECT * FROM Actor WHERE id=?;`

const MovieIDsByActor = `SELECT group_concat(am.movie_id)
							FROM Actor a LEFT JOIN Actor_Movie am
							ON a.id=am.actor_id
							WHERE a.id = ?
							GROUP BY a.id;`

// -- Genre --

const AllGenres = `SELECT * FROM Genre ORDER BY id DESC;`

const CheckGenreExistsSQL = `SELECT COUNT(id) FROM Genre WHERE name = ?;`

const CreateGenre = `INSERT INTO Genre (name) VALUES (?);`

const FindGenreByID = `SELECT * FROM Genre WHERE id=?;`

const DeleteGenreByID = `DELETE FROM Genre WHERE id = ?;`

const MovieIDsByGenre = `SELECT g.name, COUNT(gm.movie_id)
							FROM Genre g LEFT JOIN Genre_Movie gm
							ON g.id=gm.genre_id
							WHERE g.id = ?
							GROUP BY g.id;`

const UpdateGenreName = `UPDATE Genre SET name=? WHERE id=?;`

// -- Genre_Movie --

const CreateGenreMovieCon = `INSERT INTO Genre_Movie (genre_id, movie_id) VALUES (?, ?);`

const DeleteGenresFromMovie = `DELETE FROM Genre_Movie WHERE movie_id=?`

// -- Actor_Movie --

const CreateActorMovieCon = `INSERT INTO Actor_Movie (actor_id, movie_id) VALUES (?, ?);`

const DeleteActorsFromMovie = `DELETE FROM Actor_Movie WHERE movie_id=?`

// -- Errors --

// func ReturnNotFoundError() error {
// 	var ErrNotFound = errors.New("Not Found")
// 	return ErrNotFound
// }

// type ErrNotFound struct {
// 	StatusCode int
// 	Err error
// }

// func (r *ErrNotFound) Error() string {
// 	return fmt.Sprintf("status %d: err %v", r.StatusCode, r.Err)
// }

// func CreateNotFoundError() error {
// 	return &ErrNotFound{
// 		StatusCode: 404,
// 		Err:        errors.New("Not found"),
// 	}
// }

// func main() {
// 	err := doRequest()
// 	if err != nil {
// 		fmt.Println(err)
// 	}
// 	fmt.Println("success!")
// }
