package dto

type AuthorResponse struct {
	ID       int    `json:"id"`
	NickName string `json:"nickName"`
	Avatar   string `json:"avatar"`
}
