package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"powersync-go-backend-todolist-demo/internal/persistence/types"

	_ "github.com/go-sql-driver/mysql"
)

// MySQLPersister implements the Persistence interface for MySQL.
type MySQLPersister struct {
	db *sql.DB
}

// NewMySQLPersister creates a new MySQLPersister.
func NewMySQLPersister(uri string) (types.Persistence, error) {
	db, err := sql.Open("mysql", uri)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MySQL: %w", err)
	}
	return &MySQLPersister{db: db}, nil
}

// UpdateBatch applies a batch of operations to the database.
func (p *MySQLPersister) UpdateBatch(batch []types.BatchOperation) error {
	tx, err := p.db.BeginTx(context.Background(), nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback() // Rollback is a no-op if tx is committed.

	for _, op := range batch {
		query, args, err := buildQuery(op)
		if err != nil {
			return err
		}

		if _, err := tx.ExecContext(context.Background(), query, args...); err != nil {
			return fmt.Errorf("failed to execute operation %s on table %s: %w", op.Op, op.Table, err)
		}
	}

	return tx.Commit()
}

// CreateCheckpoint creates or updates a sync checkpoint.
func (p *MySQLPersister) CreateCheckpoint(userID, clientID string) (map[string]interface{}, error) {
	query := `
		INSERT INTO checkpoints (user_id, client_id, checkpoint)
		VALUES (?, ?, 1)
		ON DUPLICATE KEY UPDATE checkpoint = checkpoint + 1;`

	_, err := p.db.Exec(query, userID, clientID)
	if err != nil {
		return nil, fmt.Errorf("failed to create or update checkpoint: %w", err)
	}

	var checkpoint int64
	err = p.db.QueryRow("SELECT checkpoint FROM checkpoints WHERE user_id = ? AND client_id = ?", userID, clientID).Scan(&checkpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve checkpoint: %w", err)
	}

	return map[string]interface{}{"checkpoint": checkpoint}, nil
}

// buildQuery constructs the SQL query for a given batch operation.
func buildQuery(op types.BatchOperation) (string, []interface{}, error) {
	table := "`" + op.Table + "`"

	switch op.Op {
	case "PUT":
		columns := make([]string, 0, len(op.Data))
		values := make([]interface{}, 0, len(op.Data))
		for k, v := range op.Data {
			columns = append(columns, "`"+k+"`")
			values = append(values, v)
		}
		columnsJoined := strings.Join(columns, ", ")
		placeholders := strings.Repeat("?, ", len(columns)-1) + "?"

		updateClauses := make([]string, 0, len(op.Data))
		for k := range op.Data {
			if k != "id" {
				col := "`" + k + "`"
				updateClauses = append(updateClauses, fmt.Sprintf("%s = VALUES(%s)", col, col))
			}
		}
		updateClause := ""
		if len(updateClauses) > 0 {
			updateClause = fmt.Sprintf("ON DUPLICATE KEY UPDATE %s", strings.Join(updateClauses, ", "))
		}

		query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) %s", table, columnsJoined, placeholders, updateClause)
		return query, values, nil

	case "PATCH":
		updateClauses := make([]string, 0, len(op.Data))
		values := make([]interface{}, 0, len(op.Data))
		for k, v := range op.Data {
			if k != "id" {
				updateClauses = append(updateClauses, "`"+k+"` = ?")
				values = append(values, v)
			}
		}
		values = append(values, op.Data["id"])

		query := fmt.Sprintf("UPDATE %s SET %s WHERE id = ?", table, strings.Join(updateClauses, ", "))
		return query, values, nil

	case "DELETE":
		query := fmt.Sprintf("DELETE FROM %s WHERE id = ?", table)
		return query, []interface{}{op.Data["id"]}, nil
	}

	return "", nil, fmt.Errorf("unsupported operation type: %s", op.Op)
}
