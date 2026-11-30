package models

type Product struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Picture     string `json:"picture"`
	Description string `json:"description"`
	Price       int    `json:"price"`
	Stock       int    `json:"stock"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}