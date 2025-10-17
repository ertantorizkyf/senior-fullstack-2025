package models

type User struct {
	Password string `json:"password"`
	Realname string `json:"realname"`
	Email    string `json:"email"`
}
