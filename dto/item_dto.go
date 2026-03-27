package dto

import (
	"marketplace/domain"

	"github.com/google/uuid"
)

type ItemDTO struct {
	ID        *string `json:"id"`
	ShopId    *string `json:"shop_id"`
	Price     *int    `json:"price"`
	Name      *string `json:"name"`
	CreatedAt *int64  `json:"created_at"`
	UpdatedAt *int64  `json:"updated_at"`
}

func (dto *ItemDTO) ToDomain(item *domain.Item) {
	if item.Id() == "" {
		item.SetID(uuid.New().String())
	}
	if dto.ShopId !=nil{
		item.SetShopID(*dto.ShopId)
	}
}

