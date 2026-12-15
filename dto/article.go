package dto

import "time"

type CreateArticleRequest struct {
	GameErogsID int    `json:"gameErogsId"`
	Title       string `json:"title"`
	Content     string `json:"content"`
}

type UpdateArticleRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

type ArticleResponse struct {
	UserID      int                `json:"userId"`
	GameErogsID int                `json:"gameErogsId"`
	Title       string             `json:"title"`
	Content     string             `json:"content"`
	CreatedAt   time.Time          `json:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt"`
	User        *AuthorResponse    `json:"user,omitempty"`
	GameErogs   *GameErogsResponse `json:"gameErogs,omitempty"`
}
