package domain

import "errors"



type Item struct {
	id        string
	shopId    string
	price     int
	name      string
	createdAt int64
	updatedAt int64
}
type ID string

func (i *Item) Price() int {
	return i.price
}

func (i *Item) Name() string {
	return i.name
}

func (i *Item) Id() string {
	return i.id
}

func (i *Item) ShopId() string {
	return i.shopId
}

func (i *Item) SetPrice(price int) {
	i.price = price * Integer
}

func (i *Item) SetName(name string) error {
	if name == "" {
		return errors.New("invalid Name")
	}
	i.name = name
	return nil
}

func (i *Item) SetID(id string) error {
	if id == "" {
		return errors.New("invalid Id")
	}
	i.id = id
	return nil
}

func (i *Item) SetShopID(shopID string) error {
	if shopID == "" {
		return errors.New("invalid ShopID")
	}
	i.shopId = shopID
	return nil
}
