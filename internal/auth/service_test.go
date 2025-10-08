package auth_test

import (
	"godemo/internal/auth"
	"godemo/internal/user"
	"testing"
)

type MockUserRepository struct{}

func (repo *MockUserRepository) Create(u *user.User) (*user.User, error) {
	return &user.User{
		Email: "d@f.ru",
	}, nil
}

func (repo *MockUserRepository) FindByEmail(email string) (*user.User, error) {
	return nil, nil
}

func TestRegisterSuccess(t *testing.T) {
	const Initialemail = "d@f.ru"
	authService := auth.NewAuthService(&MockUserRepository{})
	email, err := authService.Register("d@f.ru", "2", "Rusua")
	if err != nil {
		t.Fatal(err)
	}
	if email != Initialemail {
		t.Fatalf("Email %s do not math %s ", email, Initialemail)
	}
}
