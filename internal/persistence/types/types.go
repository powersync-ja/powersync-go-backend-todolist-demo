package types

// BatchOperation represents a single database operation in a batch.
type BatchOperation struct {
	Op    string                 `json:"op"`
	Table string                 `json:"table"`
	ID    string                 `json:"id"`
	Data  map[string]interface{} `json:"data"`
}

// Persistence is the interface for all database operations.
type Persistence interface {
	UpdateBatch(batch []BatchOperation) error
	CreateCheckpoint(userID, clientID string) (map[string]interface{}, error)
}
