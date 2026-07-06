package ports

import (
	"mkp-backend-test/internal/apps/showtimes/domain/model"
)

type ShowtimeRepository interface {
	Create(showtime *model.Showtime) error
	GetAll() ([]model.Showtime, error)
	Update(id string, showtime *model.Showtime) error
	Delete(id string) error
	GetMovies() ([]model.Movie, error)
	GetStudios() ([]model.Studio, error)
}
