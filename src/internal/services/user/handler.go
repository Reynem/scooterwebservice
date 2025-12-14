package user

import (
	"context"
	"errors"
	api "scooterwebservice/pkg/api/proto/user"
	"strings"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type Handler struct {
	api.UnimplementedUserServiceServer
	user           Repository
	jwtManager     *JWTManager
	internalSecret string
}

func NewHandler(user Repository, jwtManager *JWTManager, internalSecret string) *Handler {
	return &Handler{
		user:           user,
		jwtManager:     jwtManager,
		internalSecret: internalSecret,
	}
}

// Регистрация пользователя
func (h *Handler) Register(ctx context.Context, req *api.RegisterRequest) (*api.RegisterResponse, error) {
	if req.Nickname == "" {
		return nil, status.Error(codes.InvalidArgument, "nickname cannot be empty")
	}
	if req.Login == "" {
		return nil, status.Error(codes.InvalidArgument, "login cannot be empty")
	}
	if req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "password cannot be empty")
	}

	// Проверка существования пользователя
	_, err := h.user.FindByLogin(ctx, req.Login)
	if err == nil {
		return nil, status.Error(codes.AlreadyExists, "user already exists")
	}
	if err != ErrUserNotFound {
		return nil, status.Error(codes.Internal, "database error")
	}

	id := uuid.New().String()

	hashPassword, err := HashPassword(req.Password)
	if err != nil {
		return &api.RegisterResponse{}, err
	}
	user := &User{ID: id, Nickname: req.Nickname, Login: req.Login, PasswordHash: hashPassword, Balance: 0.0}

	// После проверки на наличие всех полей и отсутствие пользователя в базе создаём пользователя
	err = h.user.Create(ctx, user)
	if err != nil {
		return nil, status.Error(codes.Internal, "error creating user")
	}

	jwtToken, err := h.jwtManager.Generate(user)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate token")
	}

	return &api.RegisterResponse{Id: id, JwtToken: jwtToken, Success: true}, nil
}

// Вход пользователя
func (h *Handler) Login(ctx context.Context, req *api.LoginRequest) (*api.LoginResponse, error) {
	if req.Login == "" {
		return nil, status.Error(codes.InvalidArgument, "login cannot be empty")
	}
	if req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "password cannot be empty")
	}

	user, err := h.user.FindByLogin(ctx, req.Login)
	if err == ErrUserNotFound {
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "database error")
	}

	if !CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}

	jwtToken, err := h.jwtManager.Generate(user)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate token")
	}

	return &api.LoginResponse{Id: user.ID, JwtToken: jwtToken, Success: true}, nil
}

// Метод для извлечения JWT токена из контекста и его проверки
func (h *Handler) authenticate(ctx context.Context) (string, error) {
	meta, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", status.Error(codes.Unauthenticated, "metadata not found")
	}

	authHeaders := meta.Get("authorization")
	if len(authHeaders) == 0 {
		return "", status.Error(codes.Unauthenticated, "authorization header is missing")
	}
	token := authHeaders[0]

	const bearerPrefix = "Bearer "
	if !strings.HasPrefix(token, bearerPrefix) {
		return "", status.Error(codes.Unauthenticated, "invalid token format")
	}
	token = strings.TrimPrefix(token, bearerPrefix)

	userID, err := h.jwtManager.Verify(token)
	if err != nil {
		return "", status.Error(codes.Unauthenticated, "invalid token")
	}

	return userID, nil
}

// Получение пользователя
func (h *Handler) GetUser(ctx context.Context, req *api.GetUserRequest) (*api.GetUserResponse, error) {
	userID, err := h.authenticate(ctx)
	if err != nil {
		return nil, err
	}

	user, err := h.user.FindByID(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to get user")
	}

	return &api.GetUserResponse{
		Id:       user.ID,
		Nickname: user.Nickname,
		Login:    user.Login,
		Balance:  float32(user.Balance),
		Success:  true,
	}, nil
}

// Обновление данных пользователя
func (h *Handler) UpdateUser(ctx context.Context, req *api.UpdateUserRequest) (*api.UpdateUserResponse, error) {
	userID, err := h.authenticate(ctx)
	if err != nil {
		return nil, err
	}

	// Получаем пользователя с этим ID
	user, err := h.user.FindByID(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to get user")
	}

	updated := false

	if req.Nickname != nil {
		user.Nickname = *req.Nickname
		updated = true
	}

	if req.Login != nil {
		// Проверка, что login не занят
		existingUser, err := h.user.FindByLogin(ctx, *req.Login)
		if err == nil && existingUser.ID != user.ID {
			return nil, status.Error(codes.AlreadyExists, "user with this login already exists")
		}
		if err != nil && !errors.Is(err, ErrUserNotFound) {
			return nil, status.Error(codes.Internal, "database error")
		}
		user.Login = *req.Login
		updated = true
	}

	if req.Password != nil {
		user.PasswordHash, err = HashPassword(*req.Password)
		if err != nil {
			return nil, status.Error(codes.Internal, "failed to hash password")
		}
		updated = true
	}

	// Обновлять нечего
	if !updated {
		return nil, status.Error(codes.InvalidArgument, "no fields to update")
	}

	// Сохраняем изменения в БД
	err = h.user.Update(ctx, user)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to update user")
	}

	return &api.UpdateUserResponse{Success: true}, nil
}

// Удаление пользователя
func (h *Handler) DeleteUser(ctx context.Context, req *api.DeleteUserRequest) (*api.DeleteUserResponse, error) {
	userID, err := h.authenticate(ctx)
	if err != nil {
		return nil, err
	}

	if req.Confirmation != "DELETE" {
		return nil, status.Error(codes.InvalidArgument, "no confirmation for deletion")
	}

	// Сохраняем изменения в БД
	err = h.user.Delete(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to delete user")
	}

	return &api.DeleteUserResponse{Success: true}, nil
}

// Проверка ключа для аутентификации между сервисами
func (h *Handler) internalAuthenticate(ctx context.Context) error {
	meta, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "metadata not found")
	}

	internalSecrets := meta.Get("x-internal-secret")
	if len(internalSecrets) == 0 {
		return status.Error(codes.Unauthenticated, "internal secret required")
	}

	if internalSecrets[0] != h.internalSecret {
		return status.Error(codes.Unauthenticated, "invalid internal secret")
	}

	return nil
}

// Обновление баланса
func (h *Handler) UpdateBalance(ctx context.Context, req *api.UpdateBalanceRequest) (*api.UpdateBalanceResponse, error) {
	if err := h.internalAuthenticate(ctx); err != nil {
		return nil, err
	}

	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	if req.TransactionId == "" {
		return nil, status.Error(codes.InvalidArgument, "transaction_id is required")
	}

	err := h.user.UpdateBalance(ctx, req.Id, float64(req.Amount))
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, "failed to update balance")
	}

	// Получаем пользователя с обновлённым балансом
	user, err := h.user.FindByID(ctx, req.Id)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to get updated balance")
	}

	return &api.UpdateBalanceResponse{
		Success:    true,
		NewBalance: float32(user.Balance),
	}, nil
}

// Получение баланса пользователя
func (h *Handler) GetBalance(ctx context.Context, req *api.GetBalanceRequest) (*api.GetBalanceResponse, error) {
	if err := h.internalAuthenticate(ctx); err != nil {
		return nil, err
	}

	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	user, err := h.user.FindByID(ctx, req.Id)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, "failed to get balance")
	}

	return &api.GetBalanceResponse{
		Success: true,
		Balance: float32(user.Balance),
	}, nil
}

// Проверка токена
func (h *Handler) ValidateToken(ctx context.Context, req *api.ValidateTokenRequest) (*api.ValidateTokenResponse, error) {
	if req.JwtToken == "" {
		return &api.ValidateTokenResponse{Valid: false}, nil
	}

	id, err := h.jwtManager.Verify(req.JwtToken)
	if err != nil {
		return &api.ValidateTokenResponse{Valid: false}, nil
	}

	return &api.ValidateTokenResponse{Id: id, Valid: true}, nil
}
