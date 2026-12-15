package session

import (
	"encoding/gob"
	"errors"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	fibersession "github.com/gofiber/fiber/v3/middleware/session"

	"kurohelperservice/db"
)

const (
	storageKey = "user"
	localsKey  = "sessionUser"
)

// User is the logged-in user snapshot stored in session (not an API contract).
type User struct {
	ID          int
	UserName    string
	NickName    string
	DiscordID   string
	Avatar      string
	Description string
	Role        int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func init() {
	gob.Register(User{})
}

func ClearUser(c fiber.Ctx) error {
	sess := fibersession.FromContext(c)
	if sess == nil {
		return nil
	}
	c.Locals(localsKey, nil)
	return sess.Destroy()
}

func SetUser(c fiber.Ctx, user User) bool {
	sess := fibersession.FromContext(c)
	if sess == nil {
		return false
	}
	sess.Set(storageKey, user)
	c.Locals(localsKey, user)
	return true
}

func LoadUser(c fiber.Ctx) *User {
	if user := UserFromLocals(c); user != nil {
		return user
	}

	sess := fibersession.FromContext(c)
	if sess == nil {
		return nil
	}

	raw := sess.Get(storageKey)
	if raw == nil {
		return nil
	}

	user, ok := raw.(User)
	if !ok {
		return nil
	}

	c.Locals(localsKey, user)
	return &user
}

// UserID 回傳登入使用者的 ID，未登入時回傳 0。
func UserID(c fiber.Ctx) int {
	if me := LoadUser(c); me != nil {
		return me.ID
	}
	return 0
}

func UserFromLocals(c fiber.Ctx) *User {
	raw := c.Locals(localsKey)
	if raw == nil {
		return nil
	}

	user, ok := raw.(User)
	if !ok {
		return nil
	}

	return &user
}

func discordIDOrEmpty(discordID *string) string {
	if discordID == nil {
		return ""
	}
	return *discordID
}

func NewUser(u db.User, userName string) User {
	return User{
		ID:          u.ID,
		UserName:    userName,
		NickName:    u.Name,
		DiscordID:   discordIDOrEmpty(u.DiscordID),
		Avatar:      u.Avatar,
		Description: u.Description,
		Role:        u.Role,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
	}
}

// RefreshUser 從資料庫重新載入使用者並覆寫 session snapshot。
func RefreshUser(c fiber.Ctx, userID int) (db.User, error) {
	user, err := db.GetUser(db.Dbs, strconv.Itoa(userID))
	if err != nil {
		return user, err
	}

	auth, err := db.GetUserAuthByUserID(db.Dbs, userID)
	if err != nil {
		return user, err
	}

	if !SetUser(c, NewUser(user, auth.Username)) {
		return user, errors.New("session not available")
	}

	return user, nil
}
