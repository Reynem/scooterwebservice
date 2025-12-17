package user

import (
	"context"
	"errors"
	"fmt"
	"scooterwebservice/internal/services/user/jwt"
	"scooterwebservice/internal/services/user/models"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/metadata"
)

type UserService struct {
	repo           models.UserRepository
	jwtManager     *jwt.JWTManager
	internalSecret string
}

func NewUserService(repo models.UserRepository, jwtManager *jwt.JWTManager, internalSecret string) *UserService {
	return &UserService{
		repo:           repo,
		jwtManager:     jwtManager,
		internalSecret: internalSecret,
	}
}

func (s *UserService) Register(ctx context.Context, login, password, nickname string) (*models.AuthResult, error) {
	if login == "" {
		return nil, models.ErrEmptyLogin
	}
	if password == "" {
		return nil, models.ErrEmptyPassword
	}

	_, err := s.repo.FindByLogin(ctx, login)
	if err == nil {
		return nil, models.ErrUserAlreadyExists
	}
	if !errors.Is(err, models.ErrUserNotFound) {
		return nil, fmt.Errorf("find user: %w", err)
	}

	hash, err := hashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &models.User{
		ID:           uuid.NewString(),
		Login:        login,
		Nickname:     nickname,
		PasswordHash: hash,
		Balance:      0,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	token, err := s.jwtManager.Generate(user)
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	return &models.AuthResult{
		UserID: user.ID,
		Token:  token,
	}, nil
}

func (s *UserService) Login(ctx context.Context, login, password string) (*models.AuthResult, error) {
	if login == "" {
		return nil, models.ErrEmptyLogin
	}
	if password == "" {
		return nil, models.ErrEmptyPassword
	}

	user, err := s.repo.FindByLogin(ctx, login)
	if err != nil {
		if errors.Is(err, models.ErrUserNotFound) {
			return nil, models.ErrInvalidCredentials
		}
		return nil, fmt.Errorf("find user: %w", err)
	}

	if !checkPasswordHash(password, user.PasswordHash) {
		return nil, models.ErrInvalidCredentials
	}

	token, err := s.jwtManager.Generate(user)
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	return &models.AuthResult{UserID: user.ID, Token: token}, nil
}

func (s *UserService) GetUserByID(ctx context.Context, userID string) (*models.User, error) {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, models.ErrUserNotFound) {
			return nil, models.ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

func (s *UserService) UpdateUserByID(ctx context.Context, userID string, nickname, login, password *string) error {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	updated := false

	if nickname != nil {
		user.Nickname = *nickname
		updated = true
	}

	if login != nil {
		existing, err := s.repo.FindByLogin(ctx, *login)
		if err == nil && existing.ID != user.ID {
			return models.ErrLoginAlreadyTaken
		}
		if err != nil && !errors.Is(err, models.ErrUserNotFound) {
			return err
		}
		user.Login = *login
		updated = true
	}

	if password != nil {
		hash, err := hashPassword(*password)
		if err != nil {
			return err
		}
		user.PasswordHash = hash
		updated = true
	}

	if !updated {
		return models.ErrNothingToUpdate
	}

	return s.repo.Update(ctx, user)
}

func (s *UserService) DeleteUserByID(ctx context.Context, userID, confirmation string) error {
	if confirmation != "DELETE" {
		return models.ErrInvalidConfirmation
	}
	return s.repo.Delete(ctx, userID)
}

func (s *UserService) UpdateBalance(ctx context.Context, userID string, amount float64) (float64, error) {
	if err := s.InternalAuthenticate(ctx); err != nil {
		return 0, err
	}

	if err := s.repo.UpdateBalance(ctx, userID, amount); err != nil {
		return 0, err
	}

	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return 0, err
	}

	return user.Balance, nil
}

func (s *UserService) ValidateToken(ctx context.Context, token string) (string, error) {
	userID, err := s.jwtManager.Verify(token)
	if err != nil {
		return "", err
	}

	return userID, nil
}

// --- helpers ---

func (s *UserService) InternalAuthenticate(ctx context.Context) error {
	meta, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return models.ErrUnauthenticated
	}

	secret := meta.Get("x-internal-secret")
	if len(secret) == 0 || secret[0] != s.internalSecret {
		return models.ErrForbidden
	}

	return nil
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func checkPasswordHash(password, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
