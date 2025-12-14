package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrDuplicateLogin = errors.New("login already exists")
	ErrUserNotFound   = errors.New("user not found")
)

type Repository interface {
	Create(ctx context.Context, user *User) error
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id string) error
	FindByLogin(ctx context.Context, login string) (*User, error)
	FindByID(ctx context.Context, id string) (*User, error)
	UpdateBalance(ctx context.Context, id string, amount float64) error
}

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

// Генерация хэша пароля
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// Сравниваем пароль с захэшированным паролем из базы
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// Создаём пользователя в базе
func (r *UserRepository) Create(ctx context.Context, user *User) error {
	query := `
		INSERT INTO users (id, nickname, login, password_hash, balance)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.Exec(ctx, query,
		user.ID, user.Nickname, user.Login, user.PasswordHash, user.Balance)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrDuplicateLogin
		}
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

// Обновляем пользователя в базе
func (r *UserRepository) Update(ctx context.Context, user *User) error {
	query := `
		UPDATE users
		SET nickname = $1, login = $2, password_hash = $3, updated_at = NOW()
		WHERE id = $4
	`

	_, err := r.db.Exec(ctx, query,
		user.Nickname, user.Login, user.PasswordHash, user.ID)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrDuplicateLogin
		}
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

// Удаляем пользователя из базы
func (r *UserRepository) Delete(ctx context.Context, id string) error {
	query := `
		DELETE FROM users WHERE id = $1
	`

	res, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if res.RowsAffected() == 0 {
		return ErrUserNotFound
	}

	return nil
}

// Ищем пользователя по логину
func (r *UserRepository) FindByLogin(ctx context.Context, login string) (*User, error) {
	query := `
		SELECT id, nickname, login, password_hash, balance, created_at, updated_at
		FROM users WHERE login = $1
	`

	var user User
	err := r.db.QueryRow(ctx, query, login).Scan(
		&user.ID, &user.Nickname, &user.Login, &user.PasswordHash, &user.Balance, &user.CreatedAt, &user.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	return &user, nil
}

// Ищем пользователя по id
func (r *UserRepository) FindByID(ctx context.Context, id string) (*User, error) {
	query := `
		SELECT id, nickname, login, password_hash, balance, created_at, updated_at
		FROM users WHERE id = $1
	`

	var user User
	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.Nickname, &user.Login, &user.PasswordHash, &user.Balance, &user.CreatedAt, &user.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	return &user, nil
}

// Обновляем баланс пользователя
func (r *UserRepository) UpdateBalance(ctx context.Context, id string, amount float64) error {
	query := `
		UPDATE users
		SET balance = balance + $1, updated_at = NOW()
		WHERE id = $2
	`

	res, err := r.db.Exec(ctx, query, amount, id)

	if err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}

	if res.RowsAffected() == 0 {
		return ErrUserNotFound
	}

	return nil
}
