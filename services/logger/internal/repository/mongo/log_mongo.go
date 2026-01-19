package mongo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/naruneph/go-micro/services/logger/internal/domain"
	"github.com/naruneph/go-micro/services/logger/internal/repository"
)

const defaultTimeout = 5 * time.Second

type logRepository struct {
	client     *mongo.Client
	collection *mongo.Collection
}

// NewLogRepository creates a new MongoDB log repository.
func NewLogRepository(client *mongo.Client, database, collection string) repository.LogRepository {
	return &logRepository{
		client:     client,
		collection: client.Database(database).Collection(collection),
	}
}

// Connect establishes a connection to MongoDB.
func Connect(ctx context.Context, uri string) (*mongo.Client, error) {
	clientOptions := options.Client().ApplyURI(uri)
	clientOptions.SetConnectTimeout(10 * time.Second)

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	return client, nil
}

// Insert adds a new log entry to the database.
func (r *logRepository) Insert(ctx context.Context, entry *domain.LogEntry) error {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	now := time.Now()
	entry.CreatedAt = now
	entry.UpdatedAt = now

	result, err := r.collection.InsertOne(ctx, entry)
	if err != nil {
		return fmt.Errorf("failed to insert log entry: %w", err)
	}

	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		entry.ID = oid.Hex()
	}

	return nil
}

// FindAll retrieves all log entries from the database.
func (r *logRepository) FindAll(ctx context.Context) ([]*domain.LogEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, fmt.Errorf("failed to find log entries: %w", err)
	}
	defer cursor.Close(ctx)

	var entries []*domain.LogEntry
	if err := cursor.All(ctx, &entries); err != nil {
		return nil, fmt.Errorf("failed to decode log entries: %w", err)
	}

	return entries, nil
}

// FindByID retrieves a log entry by its ID.
func (r *logRepository) FindByID(ctx context.Context, id string) (*domain.LogEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid object ID: %w", err)
	}

	var entry domain.LogEntry
	err = r.collection.FindOne(ctx, bson.M{"_id": oid}).Decode(&entry)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find log entry: %w", err)
	}

	return &entry, nil
}

// Ping checks if MongoDB is available and responsive.
func (r *logRepository) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	return r.client.Ping(ctx, nil)
}
