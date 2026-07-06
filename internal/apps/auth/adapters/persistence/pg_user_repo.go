package persistence

import (
	"database/sql"
	"errors"
	"mkp-backend-test/internal/apps/auth/application/ports"
	"mkp-backend-test/internal/apps/auth/domain/model"
)

type pgUserRepository struct {
	db *sql.DB
}

func NewPgUserRepository(db *sql.DB) ports.UserRepository {
	return &pgUserRepository{
		db: db,
	}
}

func (r *pgUserRepository) FindByEmail(email string) (*model.User, error) {
	var user model.User

	query := `SELECT id, email, password_hash FROM users WHERE email = $1`

	err := r.db.QueryRow(query, email).Scan(&user.ID, &user.Email, &user.PasswordHash)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}
