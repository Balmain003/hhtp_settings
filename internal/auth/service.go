package auth

import (
	"errors"
	"godemo/internal/user"
	"godemo/pkg/di"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	UserRepository di.IUserRepository
}

func NewAuthService(userRepository di.IUserRepository) *AuthService {
	return &AuthService{
		UserRepository: userRepository,
	}
}

func (authService *AuthService) Register(email, password, name string) (string, error) {
	existedUser, _ := authService.UserRepository.FindByEmail(email)
	if existedUser != nil {
		return "", errors.New(ErrUserExist)
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", nil
	}
	user := &user.User{
		Email:    email,
		Password: string(hashedPassword),
		Name:     name,
	}
	_, err = authService.UserRepository.Create(user)
	if err != nil {
		return "", err
	}
	return user.Email, nil
}

func (authService *AuthService) Login(email, password string) (string, error) {
	existedUser, _ := authService.UserRepository.FindByEmail(email)
	if existedUser == nil {
		return "", errors.New(ErrWrongCredetials)
	}
	err := bcrypt.CompareHashAndPassword([]byte(existedUser.Password), []byte(password))
	if err != nil {
		return "", errors.New(ErrWrongCredetials)
	}
	return existedUser.Email, nil
}
