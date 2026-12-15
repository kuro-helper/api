package session

import (
	"reflect"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/valyala/fasthttp"

	"kurohelperservice/db"
)

func TestUserID(t *testing.T) {
	app := fiber.New()
	c := app.AcquireCtx(&fasthttp.RequestCtx{})
	defer app.ReleaseCtx(c)

	if got := UserID(c); got != 0 {
		t.Fatalf("guest ID = %d, want 0", got)
	}

	c.Locals(localsKey, User{ID: 7})
	if got := UserID(c); got != 7 {
		t.Fatalf("logged-in user ID = %d, want 7", got)
	}
}

func TestNewUser(t *testing.T) {
	discordID := "123456789012345678"
	empty := ""
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	updated := created.Add(time.Hour)
	for _, tc := range []struct {
		name   string
		id     *string
		wantID string
	}{
		{"nil discord", nil, ""}, {"empty discord", &empty, ""}, {"discord", &discordID, discordID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := db.User{ID: 7, Name: "暱稱", DiscordID: tc.id, Avatar: "avatar", Description: "簡介", Role: db.UserRoleOwner, CreatedAt: created, UpdatedAt: updated}
			want := User{ID: 7, UserName: "account", NickName: "暱稱", DiscordID: tc.wantID, Avatar: "avatar", Description: "簡介", Role: db.UserRoleOwner, CreatedAt: created, UpdatedAt: updated}
			if got := NewUser(input, "account"); !reflect.DeepEqual(got, want) {
				t.Fatalf("got %#v, want %#v", got, want)
			}
		})
	}
}
