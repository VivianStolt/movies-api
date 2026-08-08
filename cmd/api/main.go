package main

import (
	"database/sql"
	"fmt"
	"log"
	"movies-API/internal/models/sqlite"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

type service struct {
	posts *sqlite.Repository
}

func main() {
	// connect to the SQLite database
	db, err := sql.Open("sqlite3", "./movies_database.db?_pragma=foreign_keys(1)")
	if err != nil {
		fmt.Println(err)
		return
	}

	defer db.Close()

	service := service{
		posts: sqlite.NewRepository(db),
	}

	handler := service.routes()
	// create the genre table
	// _, err = CreateTable(db)
	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }

	fmt.Println("Server is running on http://localhost:8080")

	err = http.ListenAndServe(":8080", handler)
	if err != nil {
		log.Fatal(err)
	}
}

func CreateTable(db *sql.DB) (sql.Result, error) {
	sql := `CREATE TABLE IF NOT EXISTS Actor_Movie (
        actor_id INT NOT NULL,
        movie_id INT NOT NULL,
		PRIMARY KEY (actor_id, movie_id),
		FOREIGN KEY (actor_id) REFERENCES Actor(id),
		FOREIGN KEY (movie_id) REFERENCES Movie(id)
    );`

	// sql := `DROP TABLE countries;`

	return db.Exec(sql)
}
