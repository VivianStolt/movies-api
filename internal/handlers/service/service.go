package service

import (
	"fmt"
	"movies-API/internal/models/repository"
	"net/http"
	"strconv"
)

type Service struct {
	Movies *repository.MovieRepository
	Actors *repository.ActorRepository
	Genres *repository.GenreRepository
}

func NewService(movies *repository.MovieRepository, actors *repository.ActorRepository, genres *repository.GenreRepository) *Service {
	return &Service{Movies: movies, Actors: actors, Genres: genres}
}

func pagination(w http.ResponseWriter, r *http.Request) (string, error) {
	p := r.URL.Query().Get("page")
	s := r.URL.Query().Get("size")
	pagination := ""
	if len(p) != 0 && len(s) != 0 {
		page, err := strconv.Atoi(p)
		if err != nil {
			if err != nil {
				return "", err
			}
		}
		size, err := strconv.Atoi(s)
		if err != nil {
			if err != nil {
				return "", err
			}
		}
		pagination = fmt.Sprintf(" LIMIT %d OFFSET %d", size, size*(page))
	}
	return pagination, nil
}
