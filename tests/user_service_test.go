package tests

import (
	"context"
	"testing"
	"time"

	"backend-challenge/internal/application"
	"backend-challenge/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// MockUserRepository is a mock implementation of domain.UserRepository
type MockUserRepository struct {
	mock.Mock
}

// GetWithPagination implements domain.UserRepository.
func (*MockUserRepository) GetWithPagination(ctx context.Context, req *domain.GetUsersRequest) ([]*domain.User, int64, error) {
	panic("unimplemented")
}

func (m *MockUserRepository) Create(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*domain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) GetAll(ctx context.Context) ([]*domain.User, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.User), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, id primitive.ObjectID, update *domain.UpdateUserRequest) (*domain.User, error) {
	args := m.Called(ctx, id, update)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *MockUserRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepository) Count(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

// MockAuthService is a mock implementation of domain.AuthService
type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) HashPassword(password string) (string, error) {
	args := m.Called(password)
	return args.String(0), args.Error(1)
}

func (m *MockAuthService) ComparePassword(hashedPassword, password string) error {
	args := m.Called(hashedPassword, password)
	return args.Error(0)
}

func (m *MockAuthService) GenerateToken(userID primitive.ObjectID) (string, error) {
	args := m.Called(userID)
	return args.String(0), args.Error(1)
}

func (m *MockAuthService) ValidateToken(tokenString string) (primitive.ObjectID, error) {
	args := m.Called(tokenString)
	return args.Get(0).(primitive.ObjectID), args.Error(1)
}

// Test UserService.Register
func TestUserService_Register(t *testing.T) {
	// Setup
	mockRepo := new(MockUserRepository)
	mockAuth := new(MockAuthService)
	userService := application.NewUserService(mockRepo, mockAuth)

	ctx := context.Background()
	req := &domain.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}

	t.Run("successful registration", func(t *testing.T) {
		// Mock expectations
		mockRepo.On("GetByEmail", ctx, req.Email).Return(nil, nil).Once()
		mockAuth.On("HashPassword", req.Password).Return("hashedpassword", nil).Once()
		mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.User")).Return(nil).Once()

		// Execute
		user, err := userService.Register(ctx, req)

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, req.Name, user.Name)
		assert.Equal(t, req.Email, user.Email)
		mockRepo.AssertExpectations(t)
		mockAuth.AssertExpectations(t)
	})

	t.Run("email already exists", func(t *testing.T) {
		// Reset mocks
		mockRepo = new(MockUserRepository)
		mockAuth = new(MockAuthService)
		userService = application.NewUserService(mockRepo, mockAuth)

		existingUser := &domain.User{
			ID:    primitive.NewObjectID(),
			Email: req.Email,
		}

		// Mock expectations
		mockRepo.On("GetByEmail", ctx, req.Email).Return(existingUser, nil).Once()

		// Execute
		user, err := userService.Register(ctx, req)

		// Assert
		assert.Error(t, err)
		assert.Equal(t, application.ErrEmailAlreadyExists, err)
		assert.Nil(t, user)
		mockRepo.AssertExpectations(t)
	})
}

// Test UserService.Login
func TestUserService_Login(t *testing.T) {
	// Setup
	mockRepo := new(MockUserRepository)
	mockAuth := new(MockAuthService)
	userService := application.NewUserService(mockRepo, mockAuth)

	ctx := context.Background()
	req := &domain.LoginRequest{
		Email:    "john@example.com",
		Password: "password123",
	}

	userID := primitive.NewObjectID()
	user := &domain.User{
		ID:       userID,
		Name:     "John Doe",
		Email:    req.Email,
		Password: "hashedpassword",
	}

	t.Run("successful login", func(t *testing.T) {
		// Mock expectations
		mockRepo.On("GetByEmail", ctx, req.Email).Return(user, nil).Once()
		mockAuth.On("ComparePassword", user.Password, req.Password).Return(nil).Once()
		mockAuth.On("GenerateToken", userID).Return("jwt-token", nil).Once()

		// Execute
		response, err := userService.Login(ctx, req)

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, "jwt-token", response.Token)
		assert.Equal(t, user, response.User)
		mockRepo.AssertExpectations(t)
		mockAuth.AssertExpectations(t)
	})

	t.Run("invalid credentials", func(t *testing.T) {
		// Reset mocks
		mockRepo = new(MockUserRepository)
		mockAuth = new(MockAuthService)
		userService = application.NewUserService(mockRepo, mockAuth)

		// Mock expectations - user not found
		mockRepo.On("GetByEmail", ctx, req.Email).Return(nil, nil).Once()

		// Execute
		response, err := userService.Login(ctx, req)

		// Assert
		assert.Error(t, err)
		assert.Equal(t, application.ErrInvalidCredentials, err)
		assert.Nil(t, response)
		mockRepo.AssertExpectations(t)
	})
}

// Test UserService.GetUserByID
func TestUserService_GetUserByID(t *testing.T) {
	// Setup
	mockRepo := new(MockUserRepository)
	mockAuth := new(MockAuthService)
	userService := application.NewUserService(mockRepo, mockAuth)

	ctx := context.Background()
	userID := primitive.NewObjectID()
	user := &domain.User{
		ID:        userID,
		Name:      "John Doe",
		Email:     "john@example.com",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	t.Run("user found", func(t *testing.T) {
		// Mock expectations
		mockRepo.On("GetByID", ctx, userID).Return(user, nil).Once()

		// Execute
		response, err := userService.GetUserByID(ctx, userID)

		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, user.ID, response.ID)
		assert.Equal(t, user.Name, response.Name)
		assert.Equal(t, user.Email, response.Email)
		mockRepo.AssertExpectations(t)
	})

	t.Run("user not found", func(t *testing.T) {
		// Reset mocks
		mockRepo = new(MockUserRepository)
		userService = application.NewUserService(mockRepo, mockAuth)

		// Mock expectations
		mockRepo.On("GetByID", ctx, userID).Return(nil, application.ErrUserNotFound).Once()

		// Execute
		response, err := userService.GetUserByID(ctx, userID)

		// Assert
		assert.Error(t, err)
		assert.Equal(t, application.ErrUserNotFound, err)
		assert.Nil(t, response)
		mockRepo.AssertExpectations(t)
	})
}

// Test UserService.GetUserCount
func TestUserService_GetUserCount(t *testing.T) {
	// Setup
	mockRepo := new(MockUserRepository)
	mockAuth := new(MockAuthService)
	userService := application.NewUserService(mockRepo, mockAuth)

	ctx := context.Background()

	t.Run("get count successfully", func(t *testing.T) {
		expectedCount := int64(5)

		// Mock expectations
		mockRepo.On("Count", ctx).Return(expectedCount, nil).Once()

		// Execute
		count, err := userService.GetUserCount(ctx)

		// Assert
		assert.NoError(t, err)
		assert.Equal(t, expectedCount, count)
		mockRepo.AssertExpectations(t)
	})
}
