package handler

import (
	"encoding/json"
	"kurohelper-api/dto"
	"kurohelperservice/db"
	"reflect"
	"testing"
	"time"
)

func TestToGameCommentsResponse(t *testing.T) {
	updated := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	zero := 0.0
	public := &db.User{ID: 3, Name: "玩家", Avatar: "avatar"}
	private := &db.User{ID: 7, Name: "本人", PrivateGameData: true}

	games := []db.UserGame{
		{UserID: 7, GameErogsID: 42, Comment: "私人短評", User: private, UpdatedAt: updated},
		{UserID: 3, GameErogsID: 42, Comment: "公開短評", Rating: &zero, User: public, UpdatedAt: updated},
		{UserID: 8, GameErogsID: 42, Comment: "缺少作者"},
		{UserID: 9, GameErogsID: 42, Comment: " \t\n　", User: &db.User{ID: 9}},
		{UserID: 10, GameErogsID: 42, Rating: &zero, User: &db.User{ID: 10}},
	}
	want := []dto.GameCommentResponse{
		{UserID: 7, GameErogsID: 42, Comment: "私人短評", User: dto.AuthorResponse{ID: 7, NickName: "本人"}, UpdatedAt: updated},
		{UserID: 3, GameErogsID: 42, Comment: "公開短評", Rating: &zero, User: dto.AuthorResponse{ID: 3, NickName: "玩家", Avatar: "avatar"}, UpdatedAt: updated},
	}

	for _, tc := range []struct {
		name     string
		viewerID int
		want     []dto.GameCommentResponse
	}{
		{"guest", 0, want[1:]},
		{"other user", 3, want[1:]},
		{"owner", 7, want},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := toGameCommentsResponse(games, tc.viewerID); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}

	for _, input := range [][]db.UserGame{nil, games[:1]} {
		encoded, err := json.Marshal(toGameCommentsResponse(input, 0))
		if err != nil || string(encoded) != "[]" {
			t.Errorf("empty result = %s, err = %v", encoded, err)
		}
	}
}
