package dto

import "time"

type ApplyUserGamePlansRequest struct {
	Plans []UserGamePlanChange `json:"plans"`
}

type UserGamePlanChange struct {
	Mode             string  `json:"mode"`
	ID               int     `json:"id"`
	GameErogsID      int     `json:"gameErogsId"`
	PlannedStartDate *string `json:"plannedStartDate"`
	PlannedEndDate   *string `json:"plannedEndDate"`
	SortOrder        int     `json:"sortOrder"`
	Note             string  `json:"note"`
}

type UserGamePlanChangeResult struct {
	Mode string `json:"mode"`
	ID   int    `json:"id"`
}

type ApplyUserGamePlansResponse struct {
	Results []UserGamePlanChangeResult `json:"results"`
}

type GetUserGamePlansResponse struct {
	UserID int                    `json:"userId"`
	Plans  []UserGamePlanResponse `json:"plans"`
}

type UserGamePlanResponse struct {
	ID               int                    `json:"id"`
	GameErogsID      int                    `json:"gameErogsId"`
	PlannedStartDate *string                `json:"plannedStartDate"`
	PlannedEndDate   *string                `json:"plannedEndDate"`
	SortOrder        int                    `json:"sortOrder"`
	Note             string                 `json:"note"`
	CreatedAt        time.Time              `json:"createdAt"`
	UpdatedAt        time.Time              `json:"updatedAt"`
	GameErogs        *UserGameErogsResponse `json:"gameErogs,omitempty"`
}
