package di

import "godemo/internal/user"

type IStatrepository interface {
	AddClick(linkid uint)
}

type IUserRepository interface {
	Create(user *user.User) (*user.User, error)
	FindByEmail(email string) (*user.User, error)
}
