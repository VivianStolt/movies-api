package models

import "time"

type Movie struct {
	ID          int
	Title       string
	ReleaseYear int
	Duration    int
}

type Genre struct {
	ID   int
	Name string
}

type Actor struct {
	ID        int
	Name      string
	BirthDate time.Time
}

type Genre_Movie struct {
	GenreID int
	MovieID int
}

type Actor_Movie struct {
	ActorID int
	MovieID int
}
