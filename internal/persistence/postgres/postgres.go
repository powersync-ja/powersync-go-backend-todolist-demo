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
	dataJSON, err := json.Marshal(op.Data)
	if err != nil {
		return "", nil, fmt.Errorf("failed to marshal data to JSON: %w", err)
	}

	switch op.Op {
	case "PUT":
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
		updateClauses := make([]string, 0, len(op.Data))
		for k := range op.Data {
			if k != "id" {
				col := pgx.Identifier{k}.Sanitize()
				updateClauses = append(updateClauses, fmt.Sprintf("%s = data_row.%s", col, col))
			}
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
		query := fmt.Sprintf(`
			WITH data_row AS (
				SELECT (json_populate_record(null::%s, $1::json)).*
			)
			DELETE FROM %s
			USING data_row
			WHERE %s.id = data_row.id`, table, table, table)
		return query, []interface{}{dataJSON}, nil
	}

	return "", nil, fmt.Errorf("unsupported operation type: %s", op.Op)
}
