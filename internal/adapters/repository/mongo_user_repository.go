package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"backend-challenge/internal/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoUserRepository implements domain.UserRepository using MongoDB
type MongoUserRepository struct {
	collection *mongo.Collection
}

// NewMongoUserRepository creates a new MongoDB user repository
func NewMongoUserRepository(db *mongo.Database) *MongoUserRepository {
	return &MongoUserRepository{
		collection: db.Collection("users"),
	}
}

// Create creates a new user in the database
func (r *MongoUserRepository) Create(ctx context.Context, user *domain.User) error {
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	_, err := r.collection.InsertOne(ctx, user)

	// Handle MongoDB duplicate key error
	if err != nil && isDuplicateKeyError(err) {
		return errors.New("email already exists")
	}

	return err
}

// isDuplicateKeyError checks if the error is a MongoDB duplicate key error
func isDuplicateKeyError(err error) bool {
	return strings.Contains(err.Error(), "duplicate key error") ||
		strings.Contains(err.Error(), "E11000")
}

// GetByID retrieves a user by ID
func (r *MongoUserRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*domain.User, error) {
	var user domain.User
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// GetByEmail retrieves a user by email
func (r *MongoUserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	err := r.collection.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// GetAll retrieves all users
func (r *MongoUserRepository) GetAll(ctx context.Context) ([]*domain.User, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []*domain.User
	for cursor.Next(ctx) {
		var user domain.User
		if err := cursor.Decode(&user); err != nil {
			return nil, err
		}
		users = append(users, &user)
	}

	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

// GetWithPagination retrieves users with pagination, search, and sorting
func (r *MongoUserRepository) GetWithPagination(ctx context.Context, req *domain.GetUsersRequest) ([]*domain.User, int64, error) {
	// Build filter
	filter := bson.M{}
	if req.Search != "" {
		filter = bson.M{
			"$or": []bson.M{
				{"name": bson.M{"$regex": req.Search, "$options": "i"}},
				{"email": bson.M{"$regex": req.Search, "$options": "i"}},
			},
		}
	}

	// Get total count
	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	// Build sort options
	sortField := "created_at"
	if req.SortBy != "" {
		sortField = req.SortBy
	}
	sortOrder := -1 // desc by default
	if req.Order == "asc" {
		sortOrder = 1
	}

	// Build options with pagination and sorting
	skip := int64((req.Page - 1) * req.Limit)
	findOptions := options.Find().
		SetSkip(skip).
		SetLimit(int64(req.Limit)).
		SetSort(bson.D{{Key: sortField, Value: sortOrder}})

	// Execute query
	cursor, err := r.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var users []*domain.User
	for cursor.Next(ctx) {
		var user domain.User
		if err := cursor.Decode(&user); err != nil {
			return nil, 0, err
		}
		users = append(users, &user)
	}

	if err := cursor.Err(); err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// Update updates a user
func (r *MongoUserRepository) Update(ctx context.Context, id primitive.ObjectID, update *domain.UpdateUserRequest) (*domain.User, error) {
	updateDoc := bson.M{
		"$set": bson.M{
			"updated_at": time.Now(),
		},
	}

	if update.Name != nil {
		updateDoc["$set"].(bson.M)["name"] = *update.Name
	}
	if update.Email != nil {
		updateDoc["$set"].(bson.M)["email"] = *update.Email
	}

	_, err := r.collection.UpdateOne(ctx, bson.M{"_id": id}, updateDoc)
	if err != nil {
		return nil, err
	}

	// Return the updated user
	return r.GetByID(ctx, id)
}

// Delete deletes a user
func (r *MongoUserRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

// Count returns the total number of users
func (r *MongoUserRepository) Count(ctx context.Context) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{})
}
