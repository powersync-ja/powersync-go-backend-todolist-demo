package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/url"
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
	dsn, err := formatMySQLDSN(uri)
	if err != nil {
		return nil, err
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MySQL: %w", err)
	}
	return &MySQLPersister{db: db}, nil
}

// formatMySQLDSN converts a MySQL URI to a DSN string.
func formatMySQLDSN(uri string) (string, error) {
	u, err := url.Parse(uri)
	if err != nil {
		return "", fmt.Errorf("failed to parse MySQL URI: %w", err)
	}

	password, _ := u.User.Password()
	return fmt.Sprintf("%s:%s@tcp(%s)%s", u.User.Username(), password, u.Host, u.Path), nil
}

// UpdateBatch applies a batch of operations to the database.
func (p *MySQLPersister) UpdateBatch(batch []types.BatchOperation) error {
	tx, err := p.db.BeginTx(context.Background(), nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	for _, op := range batch {
		query, args, err := buildQuery(op)
		if err != nil {
			return fmt.Errorf("failed to build query: %w", err)
		}

		result, err := tx.ExecContext(context.Background(), query, args...)
		if err != nil {
			return fmt.Errorf("failed to execute operation %s on table %s: %w", op.Op, op.Table, err)
		}

		rowsAffected, _ := result.RowsAffected()
		log.Printf("[MYSQL] %s %s id=%s rows=%d", op.Op, op.Table, op.ID, rowsAffected)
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

// getID extracts the ID from the operation, checking both op.ID and op.Data["id"]
func getID(op types.BatchOperation) (interface{}, error) {
	if op.ID != "" {
		return op.ID, nil
	}

	if id, exists := op.Data["id"]; exists && id != nil {
		return id, nil
	}

	return nil, fmt.Errorf("no ID found for operation on table %s", op.Table)
}

// buildQuery constructs the SQL query for a given batch operation.
func buildQuery(op types.BatchOperation) (string, []interface{}, error) {
	table := "`" + op.Table + "`"

	switch op.Op {
	case "PUT":
		if op.Data == nil {
			return "", nil, fmt.Errorf("no data provided for PUT operation on table %s", op.Table)
		}

		id, err := getID(op)
		if err != nil {
			return "", nil, err
		}

		withID := make(map[string]interface{})
		for k, v := range op.Data {
			withID[k] = v
		}
		withID["id"] = id

		columns := make([]string, 0, len(withID))
		values := make([]interface{}, 0, len(withID))
		for k, v := range withID {
			columns = append(columns, "`"+k+"`")
			values = append(values, v)
		}
		columnsJoined := strings.Join(columns, ", ")
		placeholders := strings.Repeat("?, ", len(columns)-1) + "?"

		updateClauses := make([]string, 0, len(op.Data))
		for k := range op.Data {
			if k != "id" {
				col := "`" + k + "`"
				updateClauses = append(updateClauses, fmt.Sprintf("%s = ?", col))
				values = append(values, op.Data[k])
			}
		}

		updateClause := ""
		if len(updateClauses) > 0 {
			updateClause = fmt.Sprintf("ON DUPLICATE KEY UPDATE %s", strings.Join(updateClauses, ", "))
		}

		query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) %s", table, columnsJoined, placeholders, updateClause)
		return query, values, nil

	case "PATCH":
		data := op.Data
		if len(data) == 0 {
			return "", nil, fmt.Errorf("no data provided for PATCH operation")
		}

		id := op.ID
		if id == "" {
			if rawID, ok := data["id"]; ok && rawID != nil {
				id = fmt.Sprintf("%v", rawID)
			}
		}
		if id == "" {
			return "", nil, fmt.Errorf("no ID found for PATCH operation on table %s", op.Table)
		}

		updateClauses := make([]string, 0, len(data))
		for k := range data {
			if k != "id" {
				updateClauses = append(updateClauses, "`"+k+"` = ?")
			}
		}

		if len(updateClauses) == 0 {
			return "", nil, fmt.Errorf("no fields to update in PATCH operation")
		}

		values := make([]interface{}, 0, len(data)+1)
		for _, v := range data {
			values = append(values, v)
		}
		values = append(values, id)

		query := fmt.Sprintf("UPDATE %s SET %s WHERE `id` = ?", table, strings.Join(updateClauses, ", "))
		return query, values, nil

	case "DELETE":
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

		query := fmt.Sprintf("DELETE FROM %s WHERE `id` = ?", table)
		return query, []interface{}{id}, nil
	}

	return "", nil, fmt.Errorf("unsupported operation type: %s", op.Op)
}
