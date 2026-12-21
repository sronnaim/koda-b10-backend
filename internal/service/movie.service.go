package service

import (
	"context"

	"github.com/sronnaim/koda-b10-backend/internal/dto"
	"github.com/sronnaim/koda-b10-backend/internal/model"
	"github.com/sronnaim/koda-b10-backend/internal/repo"
)

type MovieService struct {
	mr *repo.MovieRepo
}

func NewMovieService(mr *repo.MovieRepo) *MovieService {
	return &MovieService{
		mr: mr,
	}
}

func (ms *MovieService) FindMany(ctx context.Context, q dto.GetMoviesQuery) ([]dto.Movie, error) {
	rows, err := ms.mr.Find(ctx, q)

	if err != nil {
		return nil, err
	}

	return toMovieDTOs(rows), nil
}

func (ms *MovieService) GetByID(ctx context.Context, id int) (dto.Movie, error) {
	rows, err := ms.mr.FindByID(ctx, id)

	if err != nil {
		return dto.Movie{}, err
	}

	return toMovieDTO(rows), nil
}

func (ms *MovieService) AddOne(ctx context.Context, m dto.CreateMovieBody) (int, error) {
	return ms.mr.Create(ctx, m)
}

func (ms *MovieService) UpdateOne(ctx context.Context, id int, mu dto.UpdateMovieBody) (int, error) {
	return ms.mr.Update(ctx, id, mu)
}

func toMovieDTO(rows []model.MovieWithRelations) dto.Movie {
	m := dto.Movie{
		ID:          rows[0].MovieID,
		Title:       rows[0].MovieTitle,
		Rating:      rows[0].Rating,
		ReleaseDate: rows[0].ReleaseDate,
		Genre: dto.Genre{
			ID:   rows[0].GenreID,
			Name: rows[0].GenreName,
		},
		Director: dto.Director{
			ID:        rows[0].DirectorID,
			FirstName: rows[0].DirectorFirstName,
			LastName:  rows[0].DirectorLastName,
		},
		Actors: []dto.ActorWithMovieRole{{
			ID:        rows[0].ActorID,
			FirstName: rows[0].ActorFirstName,
			LastName:  rows[0].ActorLastName,
			ActorRole: rows[0].ActorRole,
		}},
	}

	if len(rows) == 1 {
		return m
	}

	for _, row := range rows {
		m.Actors = append(m.Actors, dto.ActorWithMovieRole{
			ID:        row.ActorID,
			FirstName: row.ActorFirstName,
			LastName:  row.ActorLastName,
			ActorRole: row.ActorRole,
		})
	}

	return m
}

func toMovieDTOs(rows []model.MovieWithRelations) []dto.Movie {
	ms := make(map[int]dto.Movie)

	for _, row := range rows {
		m, ok := ms[row.MovieID]

		if ok {
			m.Actors = append(ms[row.MovieID].Actors, dto.ActorWithMovieRole{
				ID:        row.ActorID,
				FirstName: row.ActorFirstName,
				LastName:  row.ActorLastName,
				ActorRole: row.ActorRole,
			})

			ms[row.MovieID] = m

			continue
		}

		ms[row.MovieID] = toMovieDTO([]model.MovieWithRelations{row})
	}

	movies := make([]dto.Movie, 0, len(ms))

	for _, movie := range ms {
		movies = append(movies, movie)
	}

	return movies
}
