package database

import (
	"context"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoDB holds the database connection
type MongoDB struct {
	Client   *mongo.Client
	Database *mongo.Database
}

var (
	mongoInstance *MongoDB
	mongoOnce     sync.Once
	mongoError    error
)

// GetInstance returns the singleton instance of MongoDB
func GetInstance(uri, dbName string) (*MongoDB, error) {
	mongoOnce.Do(func() {
		mongoInstance, mongoError = newMongoDB(uri, dbName)
	})
	return mongoInstance, mongoError
}

// NewMongoDB creates a new MongoDB connection (deprecated, use GetInstance)
func NewMongoDB(uri, dbName string) (*MongoDB, error) {
	return GetInstance(uri, dbName)
}

// newMongoDB creates a new MongoDB connection (internal)
func newMongoDB(uri, dbName string) (*MongoDB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, err
	}

	// Ping the database to verify connection
	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	database := client.Database(dbName)

	// Create unique index on email field
	if err := createIndexes(ctx, database); err != nil {
		return nil, err
	}

	return &MongoDB{
		Client:   client,
		Database: database,
	}, nil
}

// Close closes the MongoDB connection
func (m *MongoDB) Close(ctx context.Context) error {
	return m.Client.Disconnect(ctx)
}

// createIndexes creates database indexes for better performance and constraints
func createIndexes(ctx context.Context, db *mongo.Database) error {
	userCollection := db.Collection("users")

	// Create unique index on email field
	emailIndex := mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true).SetName("email_unique"),
	}

	// Create index on created_at for sorting
	createdAtIndex := mongo.IndexModel{
		Keys:    bson.D{{Key: "created_at", Value: -1}},
		Options: options.Index().SetName("created_at_desc"),
	}

	// Create the indexes
	_, err := userCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		emailIndex,
		createdAtIndex,
	})

	return err
}
