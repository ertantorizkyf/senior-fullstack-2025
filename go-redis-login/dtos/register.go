package dtos

type RegisterReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Realname string `json:"realname"`
	Email    string `json:"email"`
}
