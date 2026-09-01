package service

import (
	"encoding/json"
	"errors"
	customerrors "movies-API/internal/errors"
	"movies-API/internal/models/repository"
	"net/http"
	"strconv"
	"strings"
)

type Service struct {
	Movies *repository.MovieRepository
	Actors *repository.ActorRepository
	Genres *repository.GenreRepository
}

func NewService(movies *repository.MovieRepository, actors *repository.ActorRepository, genres *repository.GenreRepository) *Service {
	return &Service{Movies: movies, Actors: actors, Genres: genres}
}

func pagination(r *http.Request) (string, []any, error) {
	var clauses []string
	var args []any
	p, s, err := parsePaginationArgs(r)
	if err != nil {
		return "", nil, err
	}
	if p != nil || s != nil {
		clauses = append(clauses, " LIMIT ? OFFSET ?")
		args = append(args, *s, (*p)*(*s))
	}
	return strings.Join(clauses, ""), args, nil
}

func parsePaginationArgs(r *http.Request) (*int, *int, error) {
	p := r.URL.Query().Get("page")
	s := r.URL.Query().Get("size")
	if p == "" && s == "" {
		return nil, nil, nil
	}
	if p == "" || s == "" {
		return nil, nil, customerrors.ErrBadRequest("page and size must be provided together")
	}
	page, err := strconv.Atoi(p)
	if err != nil || page < 0 {
		return nil, nil, customerrors.ErrBadRequest("page must be a non-negative integer")
	}
	size, err := strconv.Atoi(s)
	if err != nil || size <= 0 || size > 100 {
		return nil, nil, customerrors.ErrBadRequest("size must be between 1 and 100")
	}
	return &page, &size, nil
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

func writeError(w http.ResponseWriter, err error) {
	var customErr *customerrors.CustomError
	if errors.As(err, &customErr) {
		http.Error(w, customErr.Error(), customErr.Status)
		return
	}
	http.Error(w, err.Error(), http.StatusInternalServerError)
}
