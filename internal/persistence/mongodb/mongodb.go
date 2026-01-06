package mongodb

import (
	"context"
	"fmt"
	"log"
	"net/url"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"powersync-go-backend-todolist-demo/internal/persistence/types"
)

// toMongoID converts a string ID to a primitive.ObjectID if it's a valid ObjectID,
// otherwise returns the string as-is (for UUIDs or other string IDs).
func toMongoID(id string) interface{} {
	if oid, err := primitive.ObjectIDFromHex(id); err == nil {
		return oid
	}
	return id
}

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

	dbName, err := getDBNameFromURI(uri)
	if err != nil {
		return nil, err
	}

	return &MongoPersister{db: client.Database(dbName)}, nil
}

// UpdateBatch applies a batch of operations to the database.
func (p *MongoPersister) UpdateBatch(batch []types.BatchOperation) error {
	for _, op := range batch {
		collection := p.db.Collection(op.Table)

		data := op.Data
		id := op.ID
		if id == "" && data != nil {
			if dataID, ok := data["id"].(string); ok {
				id = dataID
			}
		}

		if id == "" {
			log.Printf("[MONGO] Skipping operation on table %s with no ID", op.Table)
			continue
		}

		switch op.Op {
		case "PUT":
			if data == nil {
				return fmt.Errorf("no data provided for PUT operation on table %s", op.Table)
			}
			mongoID := toMongoID(id)
			doc := make(bson.M)
			for k, v := range data {
				doc[k] = v
			}
			doc["_id"] = mongoID
			delete(doc, "id")
			opts := options.Replace().SetUpsert(true)
			result, err := collection.ReplaceOne(context.Background(), bson.M{"_id": mongoID}, doc, opts)
			if err != nil {
				return fmt.Errorf("failed to execute operation %s on table %s: %w", op.Op, op.Table, err)
			}
			log.Printf("[MONGO] PUT %s id=%s matched=%d modified=%d", op.Table, id, result.MatchedCount, result.ModifiedCount)
		case "PATCH":
			if len(data) == 0 {
				log.Printf("[MONGO] Skipping PATCH operation on table %s with no data", op.Table)
				continue
			}
			filter := bson.M{"_id": toMongoID(id)}
			updatePayload := make(bson.M)
			for k, v := range data {
				if k != "id" {
					updatePayload[k] = v
				}
			}
			if len(updatePayload) > 0 {
				update := bson.M{"$set": updatePayload}
				result, err := collection.UpdateOne(context.Background(), filter, update)
				if err != nil {
					return fmt.Errorf("failed to execute operation %s on table %s: %w", op.Op, op.Table, err)
				}
				log.Printf("[MONGO] PATCH %s id=%s matched=%d modified=%d", op.Table, id, result.MatchedCount, result.ModifiedCount)
			}
		case "DELETE":
			filter := bson.M{"_id": toMongoID(id)}
			result, err := collection.DeleteOne(context.Background(), filter)
			if err != nil {
				return fmt.Errorf("failed to execute operation %s on table %s: %w", op.Op, op.Table, err)
			}
			log.Printf("[MONGO] DELETE %s id=%s deleted=%d", op.Table, id, result.DeletedCount)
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

// getDBNameFromURI parses the database name from a MongoDB connection URI.
func getDBNameFromURI(uri string) (string, error) {
	u, err := url.Parse(uri)
	if err != nil {
		return "", fmt.Errorf("failed to parse MongoDB URI: %w", err)
	}

	if u.Path == "" || u.Path == "/" {
		return "", fmt.Errorf("database name not found in MongoDB URI")
	}

	return u.Path[1:], nil
}
