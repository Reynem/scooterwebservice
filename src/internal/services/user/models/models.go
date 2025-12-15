package models

import (
	"context"
	"errors"
	"time"
)

var (
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrEmptyLogin          = errors.New("login cannot be empty")
	ErrEmptyPassword       = errors.New("password cannot be empty")
	ErrUserAlreadyExists   = errors.New("user already exists")
	ErrUnauthenticated     = errors.New("unauthenticated")
	ErrForbidden           = errors.New("forbidden")
	ErrUserNotFound        = errors.New("user not found")
	ErrLoginAlreadyTaken   = errors.New("login already taken")
	ErrNothingToUpdate     = errors.New("nothing to update")
	ErrInvalidConfirmation = errors.New("invalid confirmation")
)

type User struct {
	ID           string    `db:"id"`
	Nickname     string    `db:"nickname"`
	Login        string    `db:"login"`
	PasswordHash string    `db:"password_hash"`
	Balance      float64   `db:"balance"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id string) error
	FindByLogin(ctx context.Context, login string) (*User, error)
	FindByID(ctx context.Context, id string) (*User, error)
	UpdateBalance(ctx context.Context, id string, amount float64) error
}

type AuthResult struct {
	UserID string
	Token  string
}
