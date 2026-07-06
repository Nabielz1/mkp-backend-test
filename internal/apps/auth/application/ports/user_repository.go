package ports

import "mkp-backend-test/internal/apps/auth/domain/model"

type UserRepository interface {
	FindByEmail(email string) (*model.User, error)
}
