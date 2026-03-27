package repository

import (
	"hello/goProj/domain"
)

type UserRepo interface {
	Save(*domain.User) error
	Get(id string) (*domain.User, error)
	Update(*domain.User) error
	Delete(id string) error
	All() error
}


//написать интерфейсы для других
// геттеры и сеттеры