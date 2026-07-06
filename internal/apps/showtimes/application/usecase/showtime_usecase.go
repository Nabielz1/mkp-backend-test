package usecase

import (
	"mkp-backend-test/internal/apps/showtimes/application/ports"
	"mkp-backend-test/internal/apps/showtimes/domain/model"
)

type ShowtimeUsecase struct {
	Repo ports.ShowtimeRepository
}

func (u *ShowtimeUsecase) CreateShowtime(s *model.Showtime) error {
	return u.Repo.Create(s)
}

func (u *ShowtimeUsecase) GetAllShowtimes() ([]model.Showtime, error) {
	return u.Repo.GetAll()
}

func (u *ShowtimeUsecase) UpdateShowtime(id string, s *model.Showtime) error {
	return u.Repo.Update(id, s)
}

func (u *ShowtimeUsecase) DeleteShowtime(id string) error {
	return u.Repo.Delete(id)
}

func (u *ShowtimeUsecase) GetMovies() ([]model.Movie, error) {
	return u.Repo.GetMovies()
}

func (u *ShowtimeUsecase) GetStudios() ([]model.Studio, error) {
	return u.Repo.GetStudios()
}
