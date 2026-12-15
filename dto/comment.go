package dto

import "time"

type GameCommentResponse struct {
	UserID      int            `json:"userId"`
	GameErogsID int            `json:"gameErogsId"`
	Comment     string         `json:"comment"`
	Rating      *float64       `json:"rating"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	User        AuthorResponse `json:"user"`
}
