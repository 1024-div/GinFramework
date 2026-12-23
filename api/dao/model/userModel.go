package model

type QueryUserLogin struct {
	Id           int64  `db:"id"`
	Username     string `db:"username"`
	Nickname     string `db:"nickname"`
	Email        string `db:"email"`
	Phone        string `db:"phone"`
	PasswordHash string `db:"password_hash"`
	Avatar       string `db:"avatar"`
	Status       int    `db:"status"`
}
