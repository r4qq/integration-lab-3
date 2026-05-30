package models

type UserInfo struct {
	ID       int    `json:"id"`
	UserName string `json:"username"`
}

type PostData struct {
	UserID int    `json:"userId"`
	Body   string `json:"body"`
}

type UserPostCount struct {
	UserName string `json:"userName"`
	Amount   int    `json:"amount"`
}
