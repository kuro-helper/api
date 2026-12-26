package handler

import (
	"errors"
	"kurohelper-api/dto"
	"kurohelper-api/session"
	"kurohelperservice/db"
	"kurohelperservice/usecase/usergameplan"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func GetUserGamePlansHandler(c fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	userID, err := strconv.Atoi(id)
	if err != nil || userID <= 0 {
		slog.Warn("GetUserGamePlansHandler bad request", "reason", "invalid id")
		return c.Status(fiber.StatusBadRequest).JSON(dto.TResponse[any]{Message: "id 格式錯誤", Data: nil})
	}
	user, err := db.GetUser(db.Dbs, strconv.Itoa(userID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			slog.Warn("GetUserGamePlansHandler not found", "userId", userID)
			return c.Status(fiber.StatusNotFound).JSON(dto.TResponse[any]{Message: "找不到該使用者", Data: nil})
		}
		slog.Error("GetUserGamePlansHandler GetUser", "err", err, "userId", userID)
		return c.Status(fiber.StatusInternalServerError).JSON(dto.TResponse[any]{Message: "發生錯誤，請稍後再試", Data: nil})
	}
	viewerID := session.UserID(c)
	if !canViewGameData(&user, viewerID) {
		slog.Warn("GetUserGamePlansHandler forbidden", "sessionUserId", viewerID, "targetId", userID)
		return c.Status(fiber.StatusForbidden).JSON(dto.TResponse[any]{Message: "無權查看該使用者的預定清單", Data: nil})
	}
	plans, err := db.GetUserGamePlansByUserID(db.Dbs, userID)
	if err != nil {
		slog.Error("GetUserGamePlansByUserID", "err", err, "userId", userID)
		return c.Status(fiber.StatusInternalServerError).JSON(dto.TResponse[any]{Message: "發生錯誤，請稍後再試", Data: nil})
	}
	slog.Info("GetUserGamePlansHandler success", "userId", userID, "count", len(plans))
	return c.Status(fiber.StatusOK).JSON(dto.TResponse[dto.GetUserGamePlansResponse]{
		Message: "ok",
		Data:    dto.GetUserGamePlansResponse{UserID: userID, Plans: toUserGamePlansResponse(plans)},
	})
}

func ApplyUserGamePlansHandler(c fiber.Ctx) error {
	me := session.LoadUser(c)
	if me == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.TResponse[any]{Message: "未登入", Data: nil})
	}
	userID, err := strconv.Atoi(strings.TrimSpace(c.Params("id")))
	if err != nil || userID <= 0 {
		slog.Warn("ApplyUserGamePlansHandler bad request", "reason", "invalid id", "sessionUserId", me.ID)
		return c.Status(fiber.StatusBadRequest).JSON(dto.TResponse[any]{Message: "id 格式錯誤", Data: nil})
	}
	if me.ID != userID {
		slog.Warn("ApplyUserGamePlansHandler forbidden", "sessionUserId", me.ID, "targetId", userID)
		return c.Status(fiber.StatusForbidden).JSON(dto.TResponse[any]{Message: "無法修改他人的預定清單", Data: nil})
	}
	var req dto.ApplyUserGamePlansRequest
	if err := c.Bind().Body(&req); err != nil || req.Plans == nil {
		slog.Warn("ApplyUserGamePlansHandler bad request", "reason", "invalid body", "userId", userID)
		return c.Status(fiber.StatusBadRequest).JSON(dto.TResponse[any]{Message: "請求格式錯誤", Data: nil})
	}
	inputs, err := toPlanInputs(req.Plans)
	if err != nil {
		slog.Warn("ApplyUserGamePlansHandler bad request", "reason", "invalid date", "userId", userID)
		return c.Status(fiber.StatusBadRequest).JSON(dto.TResponse[any]{Message: "預定日期格式錯誤，請使用 YYYY-MM-DD", Data: nil})
	}
	results, err := usergameplan.ApplyPlanChanges(db.Dbs, userID, inputs)
	if err != nil {
		if errors.Is(err, usergameplan.ErrInvalidUserGamePlan) || errors.Is(err, db.ErrInvalidUserGamePlan) || errors.Is(err, db.ErrParameterNotFound) {
			slog.Warn("ApplyUserGamePlansHandler bad request", "reason", "invalid plans", "userId", userID)
			return c.Status(fiber.StatusBadRequest).JSON(dto.TResponse[any]{Message: "預定資料不合法", Data: nil})
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			slog.Warn("ApplyUserGamePlansHandler not found", "userId", userID)
			return c.Status(fiber.StatusNotFound).JSON(dto.TResponse[any]{Message: "找不到該預定資料", Data: nil})
		}
		slog.Error("ApplyPlanChanges", "err", err, "userId", userID)
		return c.Status(fiber.StatusInternalServerError).JSON(dto.TResponse[any]{Message: "儲存失敗，請稍後再試", Data: nil})
	}
	return respondPlanChanges(c, userID, results)
}

func respondPlanChanges(c fiber.Ctx, userID int, results []usergameplan.PlanResult) error {
	counts := make(map[usergameplan.PlanMode]int)
	items := make([]dto.UserGamePlanChangeResult, 0, len(results))
	for _, result := range results {
		counts[result.Mode]++
		items = append(items, dto.UserGamePlanChangeResult{Mode: string(result.Mode), ID: result.ID})
	}
	slog.Info("ApplyUserGamePlansHandler success", "userId", userID,
		"createCount", counts[usergameplan.PlanModeCreate],
		"updateCount", counts[usergameplan.PlanModeUpdate],
		"deleteCount", counts[usergameplan.PlanModeDelete])
	return c.Status(fiber.StatusOK).JSON(dto.TResponse[dto.ApplyUserGamePlansResponse]{Message: "ok", Data: dto.ApplyUserGamePlansResponse{Results: items}})
}

func toPlanInputs(changes []dto.UserGamePlanChange) ([]usergameplan.PlanInput, error) {
	inputs := make([]usergameplan.PlanInput, 0, len(changes))
	for _, change := range changes {
		input := usergameplan.PlanInput{Mode: usergameplan.PlanMode(change.Mode), ID: change.ID, GameErogsID: change.GameErogsID, SortOrder: change.SortOrder, Note: change.Note}
		// Delete only uses the ID; other fields have no effect.
		if input.Mode != usergameplan.PlanModeDelete {
			var err error
			if input.PlannedStartDate, err = parsePlanDate(change.PlannedStartDate); err != nil {
				return nil, err
			}
			if input.PlannedEndDate, err = parsePlanDate(change.PlannedEndDate); err != nil {
				return nil, err
			}
		}
		inputs = append(inputs, input)
	}
	return inputs, nil
}

func parsePlanDate(value *string) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}
	date, err := time.Parse(time.DateOnly, *value)
	if err != nil {
		return nil, err
	}
	return &date, nil
}

func toUserGamePlansResponse(plans []db.UserGamePlan) []dto.UserGamePlanResponse {
	items := make([]dto.UserGamePlanResponse, 0, len(plans))
	for _, plan := range plans {
		items = append(items, dto.UserGamePlanResponse{
			ID: plan.ID, GameErogsID: plan.GameErogsID,
			PlannedStartDate: toPlanDateResponse(plan.PlannedStartDate),
			PlannedEndDate:   toPlanDateResponse(plan.PlannedEndDate),
			SortOrder:        plan.SortOrder, Note: plan.Note,
			CreatedAt: plan.CreatedAt, UpdatedAt: plan.UpdatedAt,
			GameErogs: toUserGameErogsResponse(plan.GameErogs),
		})
	}
	return items
}

func toPlanDateResponse(date *time.Time) *string {
	if date == nil {
		return nil
	}
	value := date.Format(time.DateOnly)
	return &value
}
