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
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// connect to the SQLite database
	db, err := sql.Open("sqlite3", "./movies_database.db?_foreign_keys=on")
	if err != nil {
		fmt.Println(err)
		return
	}

	defer db.Close()

	if err := database.CreateDatabase(db); err != nil {
		fmt.Println(err)
		return
	}

	movieRepository := repository.NewMovieRepository(db)
	actorRepository := repository.NewActorRepository(db)
	genreRepository := repository.NewGenreRepository(db)

	service := service.NewService(movieRepository, actorRepository, genreRepository)

	handler := handlers.Routes(service)

	timeoutHandler := handlers.Timeout(handler, 5*time.Second)

	caseInsensitive := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.URL.Path = strings.ToLower(r.URL.Path)
		timeoutHandler.ServeHTTP(w, r)
	})

	fmt.Println("Server is running on http://localhost:8080")

	err = http.ListenAndServe(":8080", caseInsensitive)
	if err != nil {
		log.Fatal(err)
	}
}
