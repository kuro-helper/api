package handler

import (
	"kurohelper-api/dto"

	"kurohelperservice/db"
)

func toAuthorResponse(user *db.User) dto.AuthorResponse {
	return dto.AuthorResponse{
		ID:       user.ID,
		NickName: user.Name,
		Avatar:   user.Avatar,
	}
}
