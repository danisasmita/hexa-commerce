package services

import (
	"backend/internal/core/domain"
	mocks "backend/internal/core/ports/outbound/mocks"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestUserService_Register(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockUserRepository(ctrl)
	mockHasher := mocks.NewMockPasswordHasher(ctrl)
	mockToken := mocks.NewMockTokenManager(ctrl)
	service := NewUserService(mockRepo, mockHasher, mockToken)

	ctx := context.Background()
	user := &domain.User{
		Email:    "test@example.com",
		Password: "password123",
		Name:     "Test User",
	}

	t.Run("success", func(t *testing.T) {
		mockRepo.EXPECT().
			GetByEmail(gomock.Any(), user.Email).
			Return(nil, nil)

		mockHasher.EXPECT().
			HashPassword(user.Password).
			Return("hashed_password", nil)

		mockRepo.EXPECT().
			Create(gomock.Any(), gomock.Any()).
			Return(nil)

		err := service.Register(ctx, user)
		assert.NoError(t, err)
	})

	t.Run("hashing error", func(t *testing.T) {
		mockRepo.EXPECT().
			GetByEmail(gomock.Any(), user.Email).
			Return(nil, nil)

		mockHasher.EXPECT().
			HashPassword(user.Password).
			Return("", assert.AnError)

		err := service.Register(ctx, user)
		assert.Error(t, err)
		assert.Equal(t, assert.AnError, err)
	})

	t.Run("user already exists", func(t *testing.T) {
		mockRepo.EXPECT().
			GetByEmail(gomock.Any(), user.Email).
			Return(user, nil)

		err := service.Register(ctx, user)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "user already exists")
	})

	t.Run("database error on GetByEmail", func(t *testing.T) {
		mockRepo.EXPECT().
			GetByEmail(gomock.Any(), user.Email).
			Return(nil, assert.AnError)

		err := service.Register(ctx, user)
		assert.Error(t, err)
		assert.Equal(t, assert.AnError, err)
	})

	t.Run("database error on Create", func(t *testing.T) {
		mockRepo.EXPECT().
			GetByEmail(gomock.Any(), user.Email).
			Return(nil, nil)

		mockHasher.EXPECT().
			HashPassword(user.Password).
			Return("hashed_password", nil)

		mockRepo.EXPECT().
			Create(gomock.Any(), gomock.Any()).
			Return(assert.AnError)

		err := service.Register(ctx, user)
		assert.Error(t, err)
		assert.Equal(t, assert.AnError, err)
	})
}

func TestUserService_Login(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockUserRepository(ctrl)
	mockHasher := mocks.NewMockPasswordHasher(ctrl)
	mockToken := mocks.NewMockTokenManager(ctrl)
	service := NewUserService(mockRepo, mockHasher, mockToken)

	ctx := context.Background()
	email := "test@example.com"
	password := "password123"
	hashedPassword := "hashed_password"
	dbUser := &domain.User{
		ID:       1,
		Email:    email,
		Password: hashedPassword,
	}

	t.Run("success login", func(t *testing.T) {
		mockRepo.EXPECT().
			GetByEmail(gomock.Any(), email).
			Return(dbUser, nil)

		mockHasher.EXPECT().
			CheckPasswordHash(password, hashedPassword).
			Return(true)

		mockToken.EXPECT().
			GenerateToken(dbUser.ID).
			Return("valid_token", nil)

		token, err := service.Login(ctx, email, password)
		assert.NoError(t, err)
		assert.Equal(t, "valid_token", token)
	})

	t.Run("token generation error", func(t *testing.T) {
		mockRepo.EXPECT().
			GetByEmail(gomock.Any(), email).
			Return(dbUser, nil)

		mockHasher.EXPECT().
			CheckPasswordHash(password, hashedPassword).
			Return(true)

		mockToken.EXPECT().
			GenerateToken(dbUser.ID).
			Return("", assert.AnError)

		token, err := service.Login(ctx, email, password)
		assert.Error(t, err)
		assert.Empty(t, token)
		assert.Equal(t, assert.AnError, err)
	})

	t.Run("database error", func(t *testing.T) {
		mockRepo.EXPECT().
			GetByEmail(gomock.Any(), email).
			Return(nil, assert.AnError)

		token, err := service.Login(ctx, email, password)
		assert.Error(t, err)
		assert.Empty(t, token)
		assert.Equal(t, assert.AnError, err)
	})

	t.Run("invalid password", func(t *testing.T) {
		mockRepo.EXPECT().
			GetByEmail(gomock.Any(), email).
			Return(dbUser, nil)

		mockHasher.EXPECT().
			CheckPasswordHash(password, hashedPassword).
			Return(false)

		token, err := service.Login(ctx, email, password)
		assert.Error(t, err)
		assert.Empty(t, token)
		assert.Equal(t, "invalid email or password", err.Error())
	})

	t.Run("user not found", func(t *testing.T) {
		mockRepo.EXPECT().
			GetByEmail(gomock.Any(), email).
			Return(nil, nil)

		token, err := service.Login(ctx, email, password)
		assert.Error(t, err)
		assert.Empty(t, token)
		assert.Equal(t, "invalid email or password", err.Error())
	})
}

func TestUserService_GetUserByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockUserRepository(ctrl)
	mockHasher := mocks.NewMockPasswordHasher(ctrl)
	mockToken := mocks.NewMockTokenManager(ctrl)
	service := NewUserService(mockRepo, mockHasher, mockToken)

	ctx := context.Background()
	userID := "1"
	user := &domain.User{
		ID:    1,
		Email: "test@example.com",
		Name:  "Test User",
	}

	t.Run("success", func(t *testing.T) {
		mockRepo.EXPECT().
			GetByID(gomock.Any(), userID).
			Return(user, nil)

		result, err := service.GetUserByID(ctx, userID)
		assert.NoError(t, err)
		assert.Equal(t, user, result)
	})

	t.Run("not found", func(t *testing.T) {
		mockRepo.EXPECT().
			GetByID(gomock.Any(), userID).
			Return(nil, errors.New("not found"))

		result, err := service.GetUserByID(ctx, userID)
		assert.Error(t, err)
		assert.Nil(t, result)
	})
}



