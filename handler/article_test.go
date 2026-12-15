package handler

import (
	"kurohelper-api/dto"
	"kurohelperservice/db"
	"reflect"
	"testing"
	"time"
)

func TestValidArticleText(t *testing.T) {
	for _, tc := range []struct {
		title, content string
		want           bool
	}{
		{" 標題 ", "    Markdown 程式碼\n", true},
		{"", "內容", false},
		{" \t　", "內容", false},
		{"標題", "", false},
		{"標題", "\n　", false},
	} {
		if got := validArticleText(tc.title, tc.content); got != tc.want {
			t.Errorf("validArticleText(%q, %q) = %v, want %v", tc.title, tc.content, got, tc.want)
		}
	}
}

func TestToArticlesResponse(t *testing.T) {
	articles := []db.UserGameArticle{
		{UserID: 7, GameErogsID: 42, User: &db.User{ID: 7, PrivateGameData: true}},
		{UserID: 3, GameErogsID: 42, User: &db.User{ID: 3}},
		{UserID: 8, GameErogsID: 42},
	}
	want := []dto.ArticleResponse{
		{UserID: 7, GameErogsID: 42, User: &dto.AuthorResponse{ID: 7}},
		{UserID: 3, GameErogsID: 42, User: &dto.AuthorResponse{ID: 3}},
	}

	for _, tc := range []struct {
		name     string
		viewerID int
		want     []dto.ArticleResponse
	}{
		{"guest", 0, want[1:]},
		{"other user", 3, want[1:]},
		{"owner", 7, want},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := toArticlesResponse(articles, tc.viewerID); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}

	for _, input := range [][]db.UserGameArticle{nil, articles[:1]} {
		if got := toArticlesResponse(input, 0); got == nil || len(got) != 0 {
			t.Fatalf("want non-nil empty articles, got %#v", got)
		}
	}
}

func TestToArticleResponse(t *testing.T) {
	date := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	for _, withUser := range []bool{false, true} {
		for _, withGame := range []bool{false, true} {
			input := db.UserGameArticle{UserID: 1, GameErogsID: 2, Title: "標題", Content: "內容\n", CreatedAt: date, UpdatedAt: date.Add(time.Hour)}
			want := dto.ArticleResponse{UserID: 1, GameErogsID: 2, Title: "標題", Content: "內容\n", CreatedAt: date, UpdatedAt: date.Add(time.Hour)}
			if withUser {
				input.User = &db.User{ID: 1, Name: "暱稱", Avatar: "avatar"}
				want.User = &dto.AuthorResponse{ID: 1, NickName: "暱稱", Avatar: "avatar"}
			}
			if withGame {
				input.GameErogs = &db.GameErogs{ID: 2, BrandErogsID: 3, Name: "遊戲", Image: "image", Category: "category", CreatedAt: date, UpdatedAt: date}
				want.GameErogs = &dto.GameErogsResponse{ID: 2, BrandErogsID: 3, Name: "遊戲", Image: "image", Category: "category", CreatedAt: date, UpdatedAt: date}
			}
			if got := toArticleResponse(input); !reflect.DeepEqual(got, want) {
				t.Fatalf("user=%v game=%v: got %#v, want %#v", withUser, withGame, got, want)
			}
		}
	}
}
