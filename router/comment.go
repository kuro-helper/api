package router

import (
	"kurohelper-api/handler"
	"kurohelper-api/middlware"

	"github.com/gofiber/fiber/v3"
)

// Comment 遊戲短評論資源
func CommentRouter(apiGroup fiber.Router) {
	group := apiGroup.Group("/comment")

	group.Get("/", middlware.TokenAuth(false), func(c fiber.Ctx) error {
		return handler.GetGameCommentsHandler(c)
	})
}
