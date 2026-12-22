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

func NewMovieService(mr *repo.MovieRepo) MovieService {
	return MovieService{
		mr: mr,
	}
}

func (ms MovieService) FindMany(ctx context.Context, q dto.GetMoviesQuery) ([]dto.Movie, error) {
	rows, err := ms.mr.Find(ctx, q)

	if err != nil {
		return nil, err
	}

	return toMovieDTOs(rows), nil
}

func (ms MovieService) GetByID(ctx context.Context, id int) (dto.Movie, error) {
	rows, err := ms.mr.FindByID(ctx, id)

	if err != nil {
		return dto.Movie{}, err
	}

	return toMovieDTO(rows), nil
}

func (ms MovieService) AddOne(ctx context.Context, m dto.CreateMovieBody) (int, error) {
	return ms.mr.Create(ctx, m)
}

func (ms MovieService) UpdateOne(ctx context.Context, id int, mu dto.UpdateMovieBody) (int, error) {
	return ms.mr.Update(ctx, id, mu)
}

func toMovieDTO(rows []model.MovieWithRelations) dto.Movie {
	if len(rows) == 0 {
		return dto.Movie{}
	}

	first := rows[0]

	m := dto.Movie{
		ID:          first.MovieID,
		Title:       first.MovieTitle,
		Rating:      first.Rating,
		ReleaseDate: first.ReleaseDate,
		Genre: dto.Genre{
			ID:   first.GenreID,
			Name: first.GenreName,
		},
		Director: dto.Director{
			ID:        first.DirectorID,
			FirstName: first.DirectorFirstName,
			LastName:  first.DirectorLastName,
		},
		Actors: make([]dto.ActorWithMovieRole, 0, len(rows)),
	}

	for _, row := range rows {
		if row.ActorID == nil {
			continue
		}

		m.Actors = append(m.Actors, dto.ActorWithMovieRole{
			ID:        *row.ActorID,
			FirstName: *row.ActorFirstName,
			LastName:  *row.ActorLastName,
			ActorRole: *row.ActorRole,
		})
	}

	return m
}

func toMovieDTOs(rows []model.MovieWithRelations) (movies []dto.Movie) {
	order := make(map[int]int)

	for _, row := range rows {
		idx, exists := order[row.MovieID]

		if exists {
			if row.ActorID == nil {
				continue
			}

			movies[idx].Actors = append(movies[idx].Actors, dto.ActorWithMovieRole{
				ID:        *row.ActorID,
				FirstName: *row.ActorFirstName,
				LastName:  *row.ActorLastName,
				ActorRole: *row.ActorRole,
			})

			continue
		}

		movies = append(
			movies,
			toMovieDTO([]model.MovieWithRelations{row}),
		)
		order[row.MovieID] = len(movies) - 1
	}

	return movies
}
