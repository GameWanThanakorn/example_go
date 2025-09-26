package domain

import (
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id primitive.ObjectID) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetAll(ctx context.Context) ([]*User, error)
	GetWithPagination(ctx context.Context, req *GetUsersRequest) ([]*User, int64, error)
	Update(ctx context.Context, id primitive.ObjectID, update *UpdateUserRequest) (*User, error)
	Delete(ctx context.Context, id primitive.ObjectID) error
	Count(ctx context.Context) (int64, error)
}

// AuthService defines the interface for authentication operations
type AuthService interface {
	HashPassword(password string) (string, error)
	ComparePassword(hashedPassword, password string) error
	GenerateToken(userID primitive.ObjectID) (string, error)
	ValidateToken(tokenString string) (primitive.ObjectID, error)
}
