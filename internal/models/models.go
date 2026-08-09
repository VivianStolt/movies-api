package models

type Movie struct {
	ID          int    `json:"ID"`
	Name        string `json:"Name"`
	ReleaseYear int    `json:"ReleaseYear"`
	Duration    int    `json:"Duration"`
}

type Actor struct {
	ID        int    `json:"ID"`
	Name      string `json:"Name"`
	BirthDate string `json:"BirthDate"`
}

type Genre struct {
	ID   int    `json:"ID"`
	Name string `json:"Name"`
}
type Genre_Movie struct {
	GenreID int
	MovieID int
}

type Actor_Movie struct {
	ActorID int
	MovieID int
}
