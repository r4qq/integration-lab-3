package models

type UserInfo struct {
	ID       int    `json:"id"`
	UserName string `json:"username"`
}

type PostData struct {
	UserID int    `json:"userId"`
	Body   string `json:"body"`
}

type PostWithUser struct {
	UserName string `json:"username"`
	Body     string `json:"body"`
}
