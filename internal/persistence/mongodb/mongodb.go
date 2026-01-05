package mongodb

import (
	"context"
	"fmt"
	"log"
	"net/url"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"powersync-go-backend-todolist-demo/internal/persistence/types"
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
		var err error

		// This logic mirrors the Node.js implementation precisely.
		data := op.Data
		id := op.ID // From single-event handlers
		if id == "" && data != nil {
			if dataID, ok := data["id"].(string); ok {
				id = dataID // From batch PUT
			}
		}

		if id == "" {
			log.Printf("[MONGO] Skipping operation on table %s with no ID: %+v", op.Table, op)
			continue
		}

		switch op.Op {
		case "PUT":
			if data == nil {
				return fmt.Errorf("no data provided for PUT operation on table %s", op.Table)
			}
			doc := make(bson.M)
			for k, v := range data {
				doc[k] = v
			}
			doc["_id"] = id
			delete(doc, "id")
			log.Printf("[MONGO] PUT: %v", doc)
			// Use ReplaceOne with upsert to match INSERT ... ON CONFLICT behavior
			opts := options.Replace().SetUpsert(true)
			_, err = collection.ReplaceOne(context.Background(), bson.M{"_id": id}, doc, opts)
		case "PATCH":
			if len(data) == 0 {
				log.Printf("[MONGO] Skipping PATCH operation on table %s with no data", op.Table)
				continue
			}
			filter := bson.M{"_id": id}
			updatePayload := make(bson.M)
			for k, v := range data {
				if k != "id" {
					updatePayload[k] = v
				}
			}
			if len(updatePayload) > 0 {
				update := bson.M{"$set": updatePayload}
				log.Printf("[MONGO] PATCH filter: %v, update: %v", filter, update)
				_, err = collection.UpdateOne(context.Background(), filter, update)
			}
		case "DELETE":
			filter := bson.M{"_id": id}
			log.Printf("[MONGO] DELETE filter: %v", filter)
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

// getDBNameFromURI parses the database name from a MongoDB connection URI.
func getDBNameFromURI(uri string) (string, error) {
	u, err := url.Parse(uri)
	if err != nil {
		return "", fmt.Errorf("failed to parse MongoDB URI: %w", err)
	}

	if u.Path == "" || u.Path == "/" {
		return "", fmt.Errorf("database name not found in MongoDB URI")
	}

	// The path will be like "/dbname", so we trim the leading slash.
	return u.Path[1:], nil
}
