package repository

import "marketplace/domain"

type UserRepo interface {
	Save(*domain.User) error
	Get(id string) (*domain.User, error)
	Update(*domain.User) error
	Delete(id string) error
	All() error
}

type ShopRepo interface {
	Save(*domain.Shop) error
	Get(id string) (*domain.Shop, error)
	Update(*domain.Shop) error
	Delete(id string) error
	All() error
	GetByUserID(string) []*domain.Shop
}

type ItemRepo interface {
	Save(*domain.Item) error
	Get(id string) (*domain.Item, error)
	Update(*domain.Item) error
	Delete(id string) error
	All(shopId string) error
}

type BalanceRepo interface {
	Save(*domain.Balance) error
	Get(id string) (*domain.Balance, error)
	Update(*domain.Balance) error
	Delete(id string) error
	All(shopId string) error
}
