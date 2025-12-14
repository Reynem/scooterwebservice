package user

import "time"

type User struct {
	ID           string    `db:"id"`
	Nickname     string    `db:"nickname"`
	Login        string    `db:"login"`
	PasswordHash string    `db:"password_hash"`
	Balance      float64   `db:"balance"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}
