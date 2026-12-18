package handler

import (
	"net/url"
	"strings"
)

// 圖片欄位可留空。非空時只接受有主機名稱的 HTTPS 網址。
func validImageURL(value string) bool {
	if value == "" {
		return true
	}
	u, err := url.Parse(value)
	return err == nil && u.Scheme == "https" && u.Hostname() != ""
}

// resolveErogsDisplayImage erogs 有圖用 erogs；否則用 games 備選圖。
// imageFromGame 表示顯示路徑屬 games（含 erogs 無圖、備選也為空的情況）。
func resolveErogsDisplayImage(erogsImage, gameImageURL string) (image string, imageFromGame bool) {
	if img := strings.TrimSpace(erogsImage); img != "" {
		return img, false
	}
	return strings.TrimSpace(gameImageURL), true
}
