package main

import (
	"database/sql"
	"fmt"
	"log"
	"movies-API/internal/database"
	"movies-API/internal/handlers"
	"movies-API/internal/handlers/service"
	"movies-API/internal/models/repository"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// connect to the SQLite database
	db, err := sql.Open("sqlite3", "./movies_database.db?_pragma=foreign_keys(1)")
	if err != nil {
		fmt.Println(err)
		return
	}

	defer db.Close()

	movieRepository := repository.NewMovieRepository(db)
	actorRepository := repository.NewActorRepository(db)
	genreRepository := repository.NewGenreRepository(db)

	service := service.NewService(movieRepository, actorRepository, genreRepository)

	repository := repository.NewMovieRepository(db)
	if err := database.CreateDatabase(repository); err != nil {
		fmt.Println(err)
		return
	}

	handler := handlers.Routes(repository)

	fmt.Println("Server is running on http://localhost:8080")

	err = http.ListenAndServe(":8080", handler)
	if err != nil {
		log.Fatal(err)
	}
}
