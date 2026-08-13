package service

import "movies-API/internal/models/repository"

type Service struct {
	Movies *repository.MovieRepository
	Actors *repository.ActorRepository
	Genres *repository.GenreRepository
}

func NewService(movies *repository.MovieRepository, actors *repository.ActorRepository, genres *repository.GenreRepository) *Service {
	return &Service{Movies: movies, Actors: actors, Genres: genres}
}
