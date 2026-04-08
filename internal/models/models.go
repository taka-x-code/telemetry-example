package models

import "time"

type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
}

type Invoice struct {
	ID      string     `json:"id"`
	Items   []Product  `json:"items"`
	Total   float64    `json:"total"`
	Status  string     `json:"status"` // pending, paid, cancelled
	Created *time.Time `json:"created"`
}

type Payment struct {
	ID          string
	InvoiceID   string
	Gateway     string
	Amount      float64
	Currency    string
	Status      string
	ReferenceID string
	Created     *time.Time
	Updated     *time.Time
}
