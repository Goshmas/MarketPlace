package dto

type UserDTO struct {
	ID        string `json:"id"`
	BalanceID string `json:"balance_id"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}
