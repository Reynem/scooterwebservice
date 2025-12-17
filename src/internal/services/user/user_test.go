package user_test

import (
	"context"
	"scooterwebservice/internal/services/user"
	"scooterwebservice/internal/services/user/jwt"
	"scooterwebservice/internal/services/user/models"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/metadata"
)

// --- Mock ---

type MockUserRepo struct {
	mock.Mock
}

func (m *MockUserRepo) Create(ctx context.Context, u *models.User) error {
	return m.Called(ctx, u).Error(0)
}

func (m *MockUserRepo) FindByLogin(ctx context.Context, login string) (*models.User, error) {
	args := m.Called(ctx, login)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepo) FindByID(ctx context.Context, id string) (*models.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepo) Update(ctx context.Context, u *models.User) error {
	return m.Called(ctx, u).Error(0)
}

func (m *MockUserRepo) Delete(ctx context.Context, id string) error {
	return m.Called(ctx, id).Error(0)
}

func (m *MockUserRepo) UpdateBalance(ctx context.Context, userID string, amount float64) error {
	return m.Called(ctx, userID, amount).Error(0)
}

// --- Tests ---

func TestUserService_Register(t *testing.T) {
	tests := []struct {
		name      string
		login     string
		password  string
		nickname  string
		mockSetup func(*MockUserRepo)
		wantErr   error
	}{
		{
			name:     "success",
			login:    "login1",
			password: "password",
			nickname: "nick1",
			mockSetup: func(m *MockUserRepo) {
				m.On("FindByLogin", mock.Anything, "login1").Return(nil, models.ErrUserNotFound)
				m.On("Create", mock.Anything, mock.AnythingOfType("*models.User")).Return(nil)
			},
		},
		{
			name:      "empty login",
			login:     "",
			password:  "password",
			nickname:  "nick1",
			mockSetup: func(m *MockUserRepo) {},
			wantErr:   models.ErrEmptyLogin,
		},
		{
			name:      "empty password",
			login:     "login1",
			password:  "",
			nickname:  "nick1",
			mockSetup: func(m *MockUserRepo) {},
			wantErr:   models.ErrEmptyPassword,
		},
		{
			name:     "user exists",
			login:    "login1",
			password: "password",
			nickname: "nick1",
			mockSetup: func(m *MockUserRepo) {
				m.On("FindByLogin", mock.Anything, "login1").Return(&models.User{ID: "user-1"}, nil)
			},
			wantErr: models.ErrUserAlreadyExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepo)
			mockJWT := jwt.NewJWTManager("secret")
			service := user.NewUserService(mockRepo, mockJWT, "internal-secret")

			tt.mockSetup(mockRepo)

			res, err := service.Register(context.Background(), tt.login, tt.password, tt.nickname)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, res)
			} else {
				require.NoError(t, err)
				assert.NotEmpty(t, res.UserID)
				assert.NotEmpty(t, res.Token)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestUserService_Login(t *testing.T) {
	passwordHash, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)

	tests := []struct {
		name      string
		login     string
		password  string
		mockSetup func(*MockUserRepo)
		wantErr   error
	}{
		{
			name:     "success",
			login:    "login1",
			password: "password",
			mockSetup: func(m *MockUserRepo) {
				userObj := &models.User{
					ID:           "user-1",
					Login:        "login1",
					Nickname:     "nick1",
					PasswordHash: string(passwordHash),
				}
				m.On("FindByLogin", mock.Anything, "login1").Return(userObj, nil)
			},
		},
		{
			name:      "empty login",
			login:     "",
			password:  "password",
			mockSetup: func(m *MockUserRepo) {},
			wantErr:   models.ErrEmptyLogin,
		},
		{
			name:      "empty password",
			login:     "login1",
			password:  "",
			mockSetup: func(m *MockUserRepo) {},
			wantErr:   models.ErrEmptyPassword,
		},
		{
			name:     "invalid credentials",
			login:    "login1",
			password: "wrong",
			mockSetup: func(m *MockUserRepo) {
				userObj := &models.User{
					ID:           "user-1",
					Login:        "login1",
					Nickname:     "nick1",
					PasswordHash: string(passwordHash),
				}
				m.On("FindByLogin", mock.Anything, "login1").Return(userObj, nil)
			},
			wantErr: models.ErrInvalidCredentials,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepo)
			mockJWT := jwt.NewJWTManager("secret")
			service := user.NewUserService(mockRepo, mockJWT, "internal-secret")

			tt.mockSetup(mockRepo)

			res, err := service.Login(context.Background(), tt.login, tt.password)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, res)
			} else {
				require.NoError(t, err)
				assert.NotEmpty(t, res.UserID)
				assert.NotEmpty(t, res.Token)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestUserService_UpdateUserByID(t *testing.T) {
	tests := []struct {
		name      string
		userID    string
		newNick   *string
		newLogin  *string
		newPass   *string
		mockSetup func(*MockUserRepo)
		wantErr   error
	}{
		{
			name:     "success",
			userID:   "user-1",
			newNick:  stringPtr("nick2"),
			newLogin: stringPtr("newlogin"),
			newPass:  stringPtr("newpass"),
			mockSetup: func(m *MockUserRepo) {
				userObj := &models.User{ID: "user-1", Login: "login1", Nickname: "nick1", PasswordHash: "hash"}
				m.On("FindByID", mock.Anything, "user-1").Return(userObj, nil)
				m.On("FindByLogin", mock.Anything, "newlogin").Return(nil, models.ErrUserNotFound)
				m.On("Update", mock.Anything, mock.AnythingOfType("*models.User")).Return(nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepo)
			mockJWT := jwt.NewJWTManager("secret")
			service := user.NewUserService(mockRepo, mockJWT, "internal-secret")

			tt.mockSetup(mockRepo)
			err := service.UpdateUserByID(context.Background(), tt.userID, tt.newNick, tt.newLogin, tt.newPass)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestUserService_DeleteUserByID(t *testing.T) {
	tests := []struct {
		name      string
		userID    string
		confirm   string
		mockSetup func(*MockUserRepo)
		wantErr   error
	}{
		{
			name:    "success",
			userID:  "user-1",
			confirm: "DELETE",
			mockSetup: func(m *MockUserRepo) {
				m.On("Delete", mock.Anything, "user-1").Return(nil)
			},
		},
		{
			name:      "wrong confirmation",
			userID:    "user-1",
			confirm:   "WRONG",
			mockSetup: func(m *MockUserRepo) {},
			wantErr:   models.ErrInvalidConfirmation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepo)
			mockJWT := jwt.NewJWTManager("secret")
			service := user.NewUserService(mockRepo, mockJWT, "internal-secret")

			tt.mockSetup(mockRepo)
			err := service.DeleteUserByID(context.Background(), tt.userID, tt.confirm)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestUserService_UpdateBalance(t *testing.T) {
	tests := []struct {
		name      string
		userID    string
		amount    float64
		mockSetup func(*MockUserRepo)
		wantErr   error
		wantBal   float64
	}{
		{
			name:   "success",
			userID: "user-1",
			amount: 50.0,
			mockSetup: func(m *MockUserRepo) {
				ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-internal-secret", "internal-secret"))
				userObj := &models.User{ID: "user-1", Balance: 100}
				m.On("UpdateBalance", ctx, "user-1", 50.0).Return(nil)
				m.On("FindByID", ctx, "user-1").Return(userObj, nil)
			},
			wantErr: nil,
			wantBal: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockUserRepo)
			mockJWT := jwt.NewJWTManager("secret")
			ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-internal-secret", "internal-secret"))
			service := user.NewUserService(mockRepo, mockJWT, "internal-secret")

			tt.mockSetup(mockRepo)
			bal, err := service.UpdateBalance(ctx, tt.userID, tt.amount)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantBal, bal)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

// --- helpers ---
func stringPtr(s string) *string { return &s }
