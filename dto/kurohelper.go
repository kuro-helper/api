package dto

import "time"

type LocalErogsGameResponse struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Image     string `json:"image"`
	Category  string `json:"category"`
	BrandID   int    `json:"brandId"`
	BrandName string `json:"brandName"`
}

type EnsureGameRequest struct {
	ErogsID int `json:"erogsId"`
}

type UpdateGameRequest struct {
	ImageURL string `json:"imageUrl"`
}

type GameResponse struct {
	ID              int       `json:"id"`
	ErogsID         *int      `json:"erogsId"`
	ImageURL        string    `json:"imageUrl"`
	UpdatedUserName string    `json:"updatedUserName"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}
