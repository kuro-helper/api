package handler

import (
	"testing"
)

func TestValidImageURL(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  bool
	}{
		{"", true},
		{"https://example.test/cover.png?size=64", true},
		{"HTTPS://example.test/avatar", true},
		{"http://example.test/cover.png", false},
		{"//example.test/cover.png", false},
		{"/cover.png", false},
		{"data:image/png;base64,AA==", false},
		{"https://", false},
		{"https:///cover.png", false},
		{"https://:443/cover.png", false},
		{"https://bad host/cover.png", false},
	} {
		if got := validImageURL(tc.value); got != tc.want {
			t.Errorf("validImageURL(%q) = %v, want %v", tc.value, got, tc.want)
		}
	}
}

func TestUnchangedHTTPAvatar(t *testing.T) {
	const original = "http://example.test/old.png"
	if !unchangedHTTPAvatar(original, original) {
		t.Error("unchanged HTTP avatar should be preserved")
	}
	if unchangedHTTPAvatar("http://example.test/new.png", original) || unchangedHTTPAvatar(original, "") {
		t.Error("new HTTP avatars should be rejected")
	}
}

func TestResolveErogsDisplayImage(t *testing.T) {
	for _, tc := range []struct {
		name, erogs, fallback, want string
		fromGame                    bool
	}{
		{"prefer erogs", " erogs.jpg ", "game.jpg", "erogs.jpg", false},
		{"fallback", "", " game.jpg ", "game.jpg", true},
		{"blank erogs", " \t", "game.jpg", "game.jpg", true},
		{"both empty", "", "", "", true},
		{"both whitespace", "\t", " \n", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			image, fromGame := resolveErogsDisplayImage(tc.erogs, tc.fallback)
			if image != tc.want || fromGame != tc.fromGame {
				t.Fatalf("got (%q, %v), want (%q, %v)", image, fromGame, tc.want, tc.fromGame)
			}
		})
	}
}
