package domain

import "errors"

type User struct {
	id        string
	balanceID string
	name      string
	createdAt int64
	updatedAt int64
}

func (c *User) ID() string {
	return c.id
}

func (c *User) Name() string {
	return c.name
}

func (c *User) SetID(id string) error {
	if id == "" {
		return errors.New("invalid ID")
	}
	c.id = id
	return nil
}

func (c *User) SetName(id string) error {
	if id == "" {
		return errors.New("invalid Name")
	}
	c.id = id
	return nil
}
