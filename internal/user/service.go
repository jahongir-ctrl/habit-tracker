package user

import (
	"github.com/jahongir-ctrl/habit-tracker/internal/auth"
	"time"
)

type UsersService struct {
	repo       *UsersRepository
	jwtManager *auth.JWTManager
}

//NewUserService

func NewUsersService(repo *UsersRepository, jwtManager *auth.JWTManager) *UsersService {
	return &UsersService{repo: repo, jwtManager: jwtManager}
}

//Register - создаёт нового пользователя

func (s *UsersService) Register(username string, email string, password string) (*User, error) {
	hashed, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}
	user := &User{
		Username:     username,
		Email:        email,
		PasswordHash: hashed,
		role:         "user",
	}
	err = s.repo.CreateUser(user)
	if err != nil {
		return nil, err
	}
	return user, nil
}

//Login - проверяет эмейл и пароль и возвращает JWT token

func (s *UsersService) Login(email, password string) (string, error) {
	user, err := s.repo.GetUserByEmail(email)
	if err != nil {
		return "", err
	}
	if !auth.CheckPassword(user.PasswordHash, password) {
		return "", err
	}

	//генерация JWT Token
	_, tokenString, _ := s.jwtManager.TokenAuth.Encode(map[string]interface{}{
		"user_id": user.ID,
		"role":    user.Role,
		"exp":     time.Now().Add(s.jwtManager.AccessTTL).Unix(),
	})
	return tokenString, nil

}
