package domain

import "errors"

type Shop struct {
	id        string
	userID    string
	balanceID string
	name      string	
	createdAt int64
	updatedAt int64
}

func (s *Shop) ID() string {
	return s.id
}

func (s *Shop) Name() string {
	return s.name
}

func (s *Shop) SetID(id string) error {
	if id == "" {
		return errors.New("invalid ID")
	}
	s.id = id
	return nil
}

func (s *Shop) SetName(name string) error {
	if name == "" {
		return errors.New("invalid Id")
	}
	s.name = name
	return nil
}

