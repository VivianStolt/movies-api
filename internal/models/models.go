package models

type Movie struct {
	ID          int     `json:"ID"`
	Title       string  `json:"Title"`
	ReleaseYear int     `json:"ReleaseYear"`
	Duration    int     `json:"Duration"`
	Actors      []Actor `json:"Actors"`
	Genres      []Genre `json:"Genres"`
	GenreIDs    string  `json:"-"`
	ActorIDs    string  `json:"-"`
}

type Actor struct {
	ID        int    `json:"ID"`
	Name      string `json:"Name"`
	BirthDate string `json:"BirthDate"`
	Movies    []Movie `json:"Movies,omitempty"`
}

type Genre struct {
	ID     int     `json:"ID"`
	Name   string  `json:"Name"`
	Movies []Movie `json:"Movies,omitempty"`
}
