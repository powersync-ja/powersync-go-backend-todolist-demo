package mongodb

import (
	"context"
	"fmt"

	"powersync-go-backend-todolist-demo/internal/persistence/types"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoPersister implements the Persistence interface for MongoDB.
type MongoPersister struct {
	db *mongo.Database
}

// NewMongoPersister creates a new MongoPersister.
func NewMongoPersister(uri string) (types.Persistence, error) {
	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI(uri))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	return &MongoPersister{db: client.Database("")}, nil // Use default DB from URI
}

// UpdateBatch applies a batch of operations to the database.
func (p *MongoPersister) UpdateBatch(batch []types.BatchOperation) error {
	for _, op := range batch {
		collection := p.db.Collection(op.Table)
		var err error

		switch op.Op {
		case "PUT":
			_, err = collection.InsertOne(context.Background(), op.Data)
		case "PATCH":
			filter := bson.M{"_id": op.Data["id"]}
			update := bson.M{"$set": op.Data}
			_, err = collection.UpdateOne(context.Background(), filter, update)
		case "DELETE":
			filter := bson.M{"_id": op.Data["id"]}
			_, err = collection.DeleteOne(context.Background(), filter)
		}

		if err != nil {
			return fmt.Errorf("failed to execute operation %s on table %s: %w", op.Op, op.Table, err)
		}
	}
	return nil
}

// CreateCheckpoint creates or updates a sync checkpoint.
func (p *MongoPersister) CreateCheckpoint(userID, clientID string) (map[string]interface{}, error) {
	collection := p.db.Collection("checkpoints")
	filter := bson.M{"user_id": userID, "client_id": clientID}
	update := bson.M{"$inc": bson.M{"checkpoint": 1}}
	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)

	var result bson.M
	err := collection.FindOneAndUpdate(context.Background(), filter, update, opts).Decode(&result)
	if err != nil {
		return nil, fmt.Errorf("failed to create or update checkpoint: %w", err)
	}

	return result, nil
}
