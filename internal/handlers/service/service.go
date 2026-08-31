package service

import (
	"encoding/json"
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

func pagination(r *http.Request) (string, error) {
	p := r.URL.Query().Get("page")
	s := r.URL.Query().Get("size")
	pagination := ""
	if len(p) != 0 || len(s) != 0 {
		if p == "" || s == "" {
			return "", fmt.Errorf("page and size must be provided together")
		}
		page, err := strconv.Atoi(p)
		if err != nil || page < 0 {
			return "", fmt.Errorf("page must be a non-negative integer")
		}
		size, err := strconv.Atoi(s)
		if err != nil || size <= 0 || size > 100 {
			return "", fmt.Errorf("size must be between 1 and 100")
		}
		pagination = fmt.Sprintf(" LIMIT %d OFFSET %d", size, size*(page))
	}
	return pagination, nil
}

type paginatedResponse struct {
	Results any `json:"results"`
	Page    int `json:"page"`
	Size    int `json:"size"`
	Total   int `json:"total"`
}

func writeResults(w http.ResponseWriter, r *http.Request, results any, total int) error {
	page, size := 0, 0
	paginated := r.URL.Query().Get("page") != "" || r.URL.Query().Get("size") != ""
	if paginated {
		page, _ = strconv.Atoi(r.URL.Query().Get("page"))
		size, _ = strconv.Atoi(r.URL.Query().Get("size"))
	}
	if !paginated {
		return json.NewEncoder(w).Encode(results)
	}
	return json.NewEncoder(w).Encode(paginatedResponse{Results: results, Page: page, Size: size, Total: total})
}
