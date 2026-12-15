package handler

import (
	"kurohelper-api/dto"
	"kurohelper-api/session"
	"log/slog"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"

	"kurohelperservice/db"
)

func GetGameCommentsHandler(c fiber.Ctx) error {
	gameErogsIDText := strings.TrimSpace(c.Query("gameErogsId"))
	gameErogsID, err := strconv.Atoi(gameErogsIDText)
	if err != nil || gameErogsID <= 0 {
		slog.Warn("GetGameCommentsHandler bad request", "reason", "invalid gameErogsId", "gameErogsId", gameErogsIDText)
		return c.Status(fiber.StatusBadRequest).JSON(dto.TResponse[any]{
			Message: "gameErogsId 須為正整數",
			Data:    nil,
		})
	}

	games, err := db.GetUserGameCommentsByGameErogsID(db.Dbs, gameErogsID)
	if err != nil {
		slog.Error("GetUserGameCommentsByGameErogsID", "err", err, "gameErogsId", gameErogsID)
		return c.Status(fiber.StatusInternalServerError).JSON(dto.TResponse[any]{
			Message: "載入短評論失敗，請稍後再試",
			Data:    nil,
		})
	}

	resp := toGameCommentsResponse(games, session.UserID(c))
	slog.Info("GetGameCommentsHandler success", "gameErogsId", gameErogsID, "count", len(resp))
	return c.Status(fiber.StatusOK).JSON(dto.TResponse[[]dto.GameCommentResponse]{
		Message: "ok",
		Data:    resp,
	})
}

func toGameCommentsResponse(games []db.UserGame, viewerID int) []dto.GameCommentResponse {
	resp := make([]dto.GameCommentResponse, 0, len(games))
	for _, game := range games {
		if !canViewGameData(game.User, viewerID) || strings.TrimSpace(game.Comment) == "" {
			continue
		}

		resp = append(resp, dto.GameCommentResponse{
			UserID:      game.UserID,
			GameErogsID: game.GameErogsID,
			Comment:     game.Comment,
			Rating:      game.Rating,
			UpdatedAt:   game.UpdatedAt,
			User:        toAuthorResponse(game.User),
		})
	}
	return resp
}
