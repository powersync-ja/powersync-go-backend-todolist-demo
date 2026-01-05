package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"powersync-go-backend-todolist-demo/internal/persistence/types"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresPersister implements the Persistence interface for PostgreSQL.
type PostgresPersister struct {
	db *pgxpool.Pool
}

// NewPostgresPersister creates a new PostgresPersister.
func NewPostgresPersister(uri string) (types.Persistence, error) {
	db, err := pgxpool.New(context.Background(), uri)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}
	return &PostgresPersister{db: db}, nil
}

// UpdateBatch applies a batch of operations to the database.
func (p *PostgresPersister) UpdateBatch(batch []types.BatchOperation) error {
	tx, err := p.db.Begin(context.Background())
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(context.Background()) // Rollback is a no-op if tx is committed.

	for _, op := range batch {
		// For PATCH operations, if no fields other than 'id' are present, there's nothing to update.
		if op.Op == "PATCH" {
			hasFieldsToUpdate := false
			for k := range op.Data {
				if k != "id" {
					hasFieldsToUpdate = true
					break
				}
			}
			if !hasFieldsToUpdate {
				continue // Skip this operation
			}
		}

		query, args, err := buildQuery(op)
		if err != nil {
			return err
		}

		if _, err := tx.Exec(context.Background(), query, args...); err != nil {
			return fmt.Errorf("failed to execute operation %s on table %s: %w", op.Op, op.Table, err)
		}
	}

	return tx.Commit(context.Background())
}

// CreateCheckpoint creates or updates a sync checkpoint.
func (p *PostgresPersister) CreateCheckpoint(userID, clientID string) (map[string]interface{}, error) {
	query := `
		INSERT INTO checkpoints(user_id, client_id, checkpoint)
		VALUES ($1, $2, 1)
		ON CONFLICT (user_id, client_id)
		DO UPDATE SET checkpoint = checkpoints.checkpoint + 1
		RETURNING checkpoint;`

	var checkpoint int64
	err := p.db.QueryRow(context.Background(), query, userID, clientID).Scan(&checkpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to create or update checkpoint: %w", err)
	}

	return map[string]interface{}{"checkpoint": checkpoint}, nil
}

// buildQuery constructs the SQL query for a given batch operation.
func buildQuery(op types.BatchOperation) (string, []interface{}, error) {
	table := pgx.Identifier{op.Table}.Sanitize()

	switch op.Op {
	case "PUT":
		// Ensure Data is not nil
		if op.Data == nil {
			return "", nil, fmt.Errorf("no data provided for PUT operation on table %s", op.Table)
		}

		dataJSON, err := json.Marshal(op.Data)
		if err != nil {
			return "", nil, fmt.Errorf("failed to marshal data to JSON: %w", err)
		}

		columns := make([]string, 0, len(op.Data))
		for k := range op.Data {
			columns = append(columns, pgx.Identifier{k}.Sanitize())
		}
		columnsJoined := strings.Join(columns, ", ")

		updateClauses := make([]string, 0, len(op.Data))
		for k := range op.Data {
			if k != "id" {
				col := pgx.Identifier{k}.Sanitize()
				updateClauses = append(updateClauses, fmt.Sprintf("%s = EXCLUDED.%s", col, col))
			}
		}
		updateClause := "DO NOTHING"
		if len(updateClauses) > 0 {
			updateClause = fmt.Sprintf("DO UPDATE SET %s", strings.Join(updateClauses, ", "))
		}

		query := fmt.Sprintf(`
			WITH data_row AS (
				SELECT (json_populate_record(null::%s, $1::json)).*
			)
			INSERT INTO %s (%s)
			SELECT %s FROM data_row
			ON CONFLICT(id) %s`, table, table, columnsJoined, columnsJoined, updateClause)
		return query, []interface{}{dataJSON}, nil

	case "PATCH":
		// Ensure Data is not nil and not empty
		if op.Data == nil {
			return "", nil, fmt.Errorf("no data provided for PATCH operation on table %s", op.Table)
		}

		// Get the ID from op.ID or op.Data["id"]
		id := op.ID
		if id == "" {
			if rawID, ok := op.Data["id"]; ok && rawID != nil {
				id = fmt.Sprintf("%v", rawID)
			}
		}
		if id == "" {
			return "", nil, fmt.Errorf("no ID found for PATCH operation on table %s", op.Table)
		}

		// Create a new map with the ID included
		dataWithID := make(map[string]interface{})
		dataWithID["id"] = id
		for k, v := range op.Data {
			if k != "id" {
				dataWithID[k] = v
			}
		}

		dataJSON, err := json.Marshal(dataWithID)
		if err != nil {
			return "", nil, fmt.Errorf("failed to marshal data to JSON: %w", err)
		}

		updateClauses := make([]string, 0, len(op.Data))
		for k := range op.Data {
			if k != "id" {
				col := pgx.Identifier{k}.Sanitize()
				updateClauses = append(updateClauses, fmt.Sprintf("%s = data_row.%s", col, col))
			}
		}

		if len(updateClauses) == 0 {
			return "", nil, fmt.Errorf("no fields to update in PATCH operation on table %s", op.Table)
		}

		query := fmt.Sprintf(`
			WITH data_row AS (
				SELECT (json_populate_record(null::%s, $1::json)).*
			)
			UPDATE %s
			SET %s
			FROM data_row
			WHERE %s.id = data_row.id`, table, table, strings.Join(updateClauses, ", "), table)
		return query, []interface{}{dataJSON}, nil

	case "DELETE":
		// Extract id from op.ID or op.Data["id"]
		id := op.ID
		if id == "" {
			if op.Data != nil {
				if rawID, ok := op.Data["id"]; ok && rawID != nil {
					id = fmt.Sprintf("%v", rawID)
				}
			}
		}
		if id == "" {
			return "", nil, fmt.Errorf("no ID found for DELETE operation on table %s", op.Table)
		}

		// Use simple parameterized query - no json_populate_record needed
		query := fmt.Sprintf(`DELETE FROM %s WHERE id = $1`, table)
		return query, []interface{}{id}, nil
	}

	return "", nil, fmt.Errorf("unsupported operation type: %s", op.Op)
}