package dto

type BalanceDTO struct {
	ID        string `json:"id"`
	Balance   int    `json:"balance"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}
