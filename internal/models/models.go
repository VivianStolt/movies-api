package models

type Movie struct {
	ID          int    `json:"ID"`
	Title       string `json:"Name"`
	ReleaseYear int    `json:"ReleaseYear"`
	Duration    int    `json:"Duration"`
	Actors      []Actor
	Genres      []Genre
	GenreIDs    string `json:"-"`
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
