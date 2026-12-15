package handler

import (
	"errors"
	"kurohelper-api/dto"
	"kurohelper-api/session"
	"log/slog"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"kurohelperservice/db"
)

func validArticleText(title, content string) bool {
	return strings.TrimSpace(title) != "" && strings.TrimSpace(content) != ""
}

func toArticleResponse(article db.UserGameArticle) dto.ArticleResponse {
	resp := dto.ArticleResponse{
		UserID:      article.UserID,
		GameErogsID: article.GameErogsID,
		Title:       article.Title,
		Content:     article.Content,
		CreatedAt:   article.CreatedAt,
		UpdatedAt:   article.UpdatedAt,
	}

	if article.User != nil {
		author := toAuthorResponse(article.User)
		resp.User = &author
	}

	if game := article.GameErogs; game != nil {
		resp.GameErogs = &dto.GameErogsResponse{
			ID:           game.ID,
			BrandErogsID: game.BrandErogsID,
			Name:         game.Name,
			Image:        game.Image,
			Category:     game.Category,
			CreatedAt:    game.CreatedAt,
			UpdatedAt:    game.UpdatedAt,
		}
	}

	return resp
}

func toArticlesResponse(articles []db.UserGameArticle, viewerID int) []dto.ArticleResponse {
	resp := make([]dto.ArticleResponse, 0, len(articles))
	for _, article := range articles {
		if !canViewGameData(article.User, viewerID) {
			continue
		}

		resp = append(resp, toArticleResponse(article))
	}
	return resp
}

func GetArticlesHandler(c fiber.Ctx) error {
	userIDText := strings.TrimSpace(c.Query("userId"))
	gameErogsIDText := strings.TrimSpace(c.Query("gameErogsId"))

	var (
		userID      int
		gameErogsID int
		err         error
	)
	if userIDText != "" {
		userID, err = strconv.Atoi(userIDText)
		if err != nil || userID <= 0 {
			slog.Warn("GetArticlesHandler bad request", "reason", "invalid userId", "userId", userIDText)
			return c.Status(fiber.StatusBadRequest).JSON(dto.TResponse[any]{
				Message: "userId 須為正整數",
				Data:    nil,
			})
		}
	}

	if gameErogsIDText != "" {
		gameErogsID, err = strconv.Atoi(gameErogsIDText)
		if err != nil || gameErogsID <= 0 {
			slog.Warn("GetArticlesHandler bad request", "reason", "invalid gameErogsId", "gameErogsId", gameErogsIDText)
			return c.Status(fiber.StatusBadRequest).JSON(dto.TResponse[any]{
				Message: "gameErogsId 須為正整數",
				Data:    nil,
			})
		}
	}

	var articles []db.UserGameArticle
	switch {
	case userID > 0 && gameErogsID > 0:
		articles, err = db.GetUserGameArticlesByUserAndGameErogsID(db.Dbs, userID, gameErogsID)
	case userID > 0:
		articles, err = db.GetUserGameArticlesByUserID(db.Dbs, userID)
	case gameErogsID > 0:
		articles, err = db.GetUserGameArticlesByGameErogsID(db.Dbs, gameErogsID)
	default:
		articles, err = db.GetAllUserGameArticles(db.Dbs)
	}
	if err != nil {
		slog.Error("GetArticles", "err", err, "userId", userID, "gameErogsId", gameErogsID)
		return c.Status(fiber.StatusInternalServerError).JSON(dto.TResponse[any]{
			Message: "載入文章失敗，請稍後再試",
			Data:    nil,
		})
	}

	resp := toArticlesResponse(articles, session.UserID(c))
	slog.Info("GetArticlesHandler success", "userId", userID, "gameErogsId", gameErogsID, "count", len(resp))
	return c.Status(fiber.StatusOK).JSON(dto.TResponse[[]dto.ArticleResponse]{
		Message: "ok",
		Data:    resp,
	})
}

func CreateArticleHandler(c fiber.Ctx) error {
	me := session.LoadUser(c)
	if me == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.TResponse[any]{
			Message: "未登入",
			Data:    nil,
		})
	}

	var req dto.CreateArticleRequest
	if err := c.Bind().Body(&req); err != nil {
		slog.Warn("CreateArticleHandler bad request", "reason", "bind body", "err", err)
		return c.Status(fiber.StatusBadRequest).JSON(dto.TResponse[any]{
			Message: "請求格式錯誤",
			Data:    nil,
		})
	}

	if req.GameErogsID <= 0 || !validArticleText(req.Title, req.Content) {
		slog.Warn("CreateArticleHandler bad request", "reason", "invalid fields", "userId", me.ID, "gameErogsId", req.GameErogsID)
		return c.Status(fiber.StatusBadRequest).JSON(dto.TResponse[any]{
			Message: "gameErogsId 須為正整數，title 與 content 不可為空",
			Data:    nil,
		})
	}

	if err := db.CreateUserGameArticle(db.Dbs, me.ID, req.GameErogsID, req.Title, req.Content); err != nil {
		if errors.Is(err, db.ErrUniqueViolation) {
			slog.Warn("CreateArticleHandler conflict", "userId", me.ID, "gameErogsId", req.GameErogsID)
			return c.Status(fiber.StatusConflict).JSON(dto.TResponse[any]{
				Message: "你已為此遊戲建立文章",
				Data:    nil,
			})
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			slog.Warn("CreateArticleHandler not found", "userId", me.ID, "gameErogsId", req.GameErogsID)
			return c.Status(fiber.StatusNotFound).JSON(dto.TResponse[any]{
				Message: "找不到該遊戲",
				Data:    nil,
			})
		}
		slog.Error("CreateUserGameArticle", "err", err, "userId", me.ID, "gameErogsId", req.GameErogsID)
		return c.Status(fiber.StatusInternalServerError).JSON(dto.TResponse[any]{
			Message: "建立文章失敗，請稍後再試",
			Data:    nil,
		})
	}

	slog.Info("CreateArticleHandler success", "userId", me.ID, "gameErogsId", req.GameErogsID)
	return c.Status(fiber.StatusCreated).JSON(dto.TResponse[any]{
		Message: "ok",
		Data:    nil,
	})
}

func UpdateArticleHandler(c fiber.Ctx) error {
	me := session.LoadUser(c)
	if me == nil || me.ID <= 0 {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.TResponse[any]{
			Message: "未登入",
			Data:    nil,
		})
	}

	gameErogsIDParam := strings.TrimSpace(c.Params("gameErogsId"))
	gameErogsID, err := strconv.Atoi(gameErogsIDParam)
	if err != nil || gameErogsID <= 0 {
		slog.Warn("UpdateArticleHandler bad request", "reason", "invalid gameErogsId", "gameErogsId", gameErogsIDParam)
		return c.Status(fiber.StatusBadRequest).JSON(dto.TResponse[any]{
			Message: "gameErogsId 須為正整數",
			Data:    nil,
		})
	}

	var req dto.UpdateArticleRequest
	if err := c.Bind().Body(&req); err != nil {
		slog.Warn("UpdateArticleHandler bad request", "reason", "bind body", "err", err)
		return c.Status(fiber.StatusBadRequest).JSON(dto.TResponse[any]{
			Message: "請求格式錯誤",
			Data:    nil,
		})
	}

	if !validArticleText(req.Title, req.Content) {
		slog.Warn("UpdateArticleHandler bad request", "reason", "invalid fields", "userId", me.ID, "gameErogsId", gameErogsID)
		return c.Status(fiber.StatusBadRequest).JSON(dto.TResponse[any]{
			Message: "title 與 content 不可為空",
			Data:    nil,
		})
	}

	if err := db.UpdateUserGameArticle(db.Dbs, me.ID, gameErogsID, req.Title, req.Content); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			slog.Warn("UpdateArticleHandler not found", "userId", me.ID, "gameErogsId", gameErogsID)
			return c.Status(fiber.StatusNotFound).JSON(dto.TResponse[any]{
				Message: "找不到該文章",
				Data:    nil,
			})
		}
		slog.Error("UpdateUserGameArticle", "err", err, "userId", me.ID, "gameErogsId", gameErogsID)
		return c.Status(fiber.StatusInternalServerError).JSON(dto.TResponse[any]{
			Message: "文章操作失敗，請稍後再試",
			Data:    nil,
		})
	}

	slog.Info("UpdateArticleHandler success", "userId", me.ID, "gameErogsId", gameErogsID)
	return c.Status(fiber.StatusOK).JSON(dto.TResponse[any]{
		Message: "ok",
		Data:    nil,
	})
}

func DeleteArticleHandler(c fiber.Ctx) error {
	me := session.LoadUser(c)
	if me == nil || me.ID <= 0 {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.TResponse[any]{
			Message: "未登入",
			Data:    nil,
		})
	}

	gameErogsIDParam := strings.TrimSpace(c.Params("gameErogsId"))
	gameErogsID, err := strconv.Atoi(gameErogsIDParam)
	if err != nil || gameErogsID <= 0 {
		slog.Warn("DeleteArticleHandler bad request", "reason", "invalid gameErogsId", "gameErogsId", gameErogsIDParam)
		return c.Status(fiber.StatusBadRequest).JSON(dto.TResponse[any]{
			Message: "gameErogsId 須為正整數",
			Data:    nil,
		})
	}

	if err := db.DeleteUserGameArticle(db.Dbs, me.ID, gameErogsID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			slog.Warn("DeleteArticleHandler not found", "userId", me.ID, "gameErogsId", gameErogsID)
			return c.Status(fiber.StatusNotFound).JSON(dto.TResponse[any]{
				Message: "找不到該文章",
				Data:    nil,
			})
		}
		slog.Error("DeleteUserGameArticle", "err", err, "userId", me.ID, "gameErogsId", gameErogsID)
		return c.Status(fiber.StatusInternalServerError).JSON(dto.TResponse[any]{
			Message: "文章操作失敗，請稍後再試",
			Data:    nil,
		})
	}

	slog.Info("DeleteArticleHandler success", "userId", me.ID, "gameErogsId", gameErogsID)
	return c.Status(fiber.StatusOK).JSON(dto.TResponse[any]{
		Message: "ok",
		Data:    nil,
	})
}
