package persistence

import (
	"database/sql"
	"mkp-backend-test/internal/apps/showtimes/application/ports"
	"mkp-backend-test/internal/apps/showtimes/domain/model"
)

type PgShowtimeRepository struct {
	DB *sql.DB
}

func NewPgShowtimeRepository(db *sql.DB) ports.ShowtimeRepository {
	return &PgShowtimeRepository{DB: db}
}

func (r *PgShowtimeRepository) Create(s *model.Showtime) error {
	return r.DB.QueryRow(
		"INSERT INTO showtimes (movie_id, studio_id, start_time, end_time, base_price, status) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id",
		s.MovieID, s.StudioID, s.StartTime, s.EndTime, s.BasePrice, s.Status,
	).Scan(&s.ID)
}

func (r *PgShowtimeRepository) GetAll() ([]model.Showtime, error) {
	rows, err := r.DB.Query("SELECT id, movie_id, studio_id, start_time, end_time, base_price, status FROM showtimes")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var showtimes []model.Showtime
	for rows.Next() {
		var s model.Showtime
		if err := rows.Scan(&s.ID, &s.MovieID, &s.StudioID, &s.StartTime, &s.EndTime, &s.BasePrice, &s.Status); err == nil {
			showtimes = append(showtimes, s)
		}
	}
	if showtimes == nil {
		showtimes = []model.Showtime{}
	}
	return showtimes, nil
}

func (r *PgShowtimeRepository) Update(id string, s *model.Showtime) error {
	_, err := r.DB.Exec(
		"UPDATE showtimes SET movie_id=$1, studio_id=$2, start_time=$3, end_time=$4, base_price=$5, status=$6 WHERE id=$7",
		s.MovieID, s.StudioID, s.StartTime, s.EndTime, s.BasePrice, s.Status, id,
	)
	return err
}

func (r *PgShowtimeRepository) Delete(id string) error {
	_, err := r.DB.Exec("DELETE FROM showtimes WHERE id=$1", id)
	return err
}

func (r *PgShowtimeRepository) GetMovies() ([]model.Movie, error) {
	rows, err := r.DB.Query("SELECT id, title, duration_minutes, genre, rating FROM movies")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var movies []model.Movie
	for rows.Next() {
		var m model.Movie
		if err := rows.Scan(&m.ID, &m.Title, &m.DurationMinutes, &m.Genre, &m.Rating); err == nil {
			movies = append(movies, m)
		}
	}
	if movies == nil {
		movies = []model.Movie{}
	}
	return movies, nil
}

func (r *PgShowtimeRepository) GetStudios() ([]model.Studio, error) {
	rows, err := r.DB.Query("SELECT id, cinema_id, name, capacity FROM studios")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var studios []model.Studio
	for rows.Next() {
		var s model.Studio
		if err := rows.Scan(&s.ID, &s.CinemaID, &s.Name, &s.Capacity); err == nil {
			studios = append(studios, s)
		}
	}
	if studios == nil {
		studios = []model.Studio{}
	}
	return studios, nil
}
