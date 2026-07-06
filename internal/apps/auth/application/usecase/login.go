package usecase

import (
	"errors"
	"mkp-backend-test/internal/apps/auth/application/ports"
	"mkp-backend-test/internal/shared/auth"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginUsecase struct {
	UserRepo ports.UserRepository
}

func (u *LoginUsecase) Execute(req LoginRequest) (string, error) {
	user, err := u.UserRepo.FindByEmail(req.Email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID.String(),
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})

	return token.SignedString(auth.JwtSecret)
}
