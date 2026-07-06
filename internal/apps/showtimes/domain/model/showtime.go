package model

import (
	"time"

	"github.com/google/uuid"
)

type Movie struct {
	ID              uuid.UUID `json:"id"`
	Title           string    `json:"title"`
	DurationMinutes int       `json:"duration_minutes"`
	Genre           string    `json:"genre"`
	Rating          string    `json:"rating"`
}

type Studio struct {
	ID       uuid.UUID `json:"id"`
	CinemaID uuid.UUID `json:"cinema_id"`
	Name     string    `json:"name"`
	Capacity int       `json:"capacity"`
}

type Showtime struct {
	ID        uuid.UUID `json:"id"`
	MovieID   uuid.UUID `json:"movie_id"`
	StudioID  uuid.UUID `json:"studio_id"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	BasePrice float64   `json:"base_price"`
	Status    string    `json:"status"`
}
