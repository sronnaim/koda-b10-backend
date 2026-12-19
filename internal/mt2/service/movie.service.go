package service

import (
	"context"

	"github.com/sronnaim/koda-b10-backend/internal/mt2/dto"
	"github.com/sronnaim/koda-b10-backend/internal/mt2/model"
	"github.com/sronnaim/koda-b10-backend/internal/mt2/repo"
)

type MovieService struct {
	mr *repo.MovieRepo
}

func NewMovieService(mr *repo.MovieRepo) *MovieService {
	return &MovieService{
		mr: mr,
	}
}

func (ms *MovieService) FindMany(ctx context.Context, q dto.MoviesQuery) ([]model.Movie, error) {
	return ms.mr.Find(ctx, q)
}

func (ms *MovieService) GetByID(ctx context.Context, id int) (model.Movie, error) {
	return ms.mr.FindByID(ctx, id)
}

func (ms *MovieService) AddOne(ctx context.Context, m dto.CreateMovieRequest) (int, error) {
	return ms.mr.Create(ctx, m)
}

func (ms *MovieService) UpdateOne(ctx context.Context, id int, mu dto.UpdateMovieRequest) (int, error) {
	return ms.mr.Update(ctx, id, mu)
}
