package mssql

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"strings"

	"powersync-go-backend-todolist-demo/internal/persistence/types"

	_ "github.com/denisenkom/go-mssqldb"
)

// MSSQLPersister implements the Persistence interface for Microsoft SQL Server.
type MSSQLPersister struct {
	db *sql.DB
}

// NewMSSQLPersister creates a new MSSQLPersister.
func NewMSSQLPersister(uri string) (types.Persistence, error) {
	dsn, err := formatMSSQLDSN(uri)
	if err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlserver", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to SQL Server: %w", err)
	}
	return &MSSQLPersister{db: db}, nil
}

// formatMSSQLDSN converts a SQL Server URI to a DSN string.
func formatMSSQLDSN(uri string) (string, error) {
	u, err := url.Parse(uri)
	if err != nil {
		return "", fmt.Errorf("failed to parse SQL Server URI: %w", err)
	}

	password, _ := u.User.Password()
	host := u.Hostname()
	port := u.Port()
	if port == "" {
		port = "1433" // Default SQL Server port
	}

	database := strings.TrimPrefix(u.Path, "/")

	dsn := fmt.Sprintf("server=%s;port=%s;user id=%s;password=%s;database=%s;encrypt=true;TrustServerCertificate=true",
		host,
		port,
		u.User.Username(),
		password,
		database)

	return dsn, nil
}

// UpdateBatch applies a batch of operations to the database.
func (p *MSSQLPersister) UpdateBatch(batch []types.BatchOperation) error {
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
		log.Printf("[MSSQL] %s %s id=%s rows=%d", op.Op, op.Table, op.ID, rowsAffected)
	}

	return tx.Commit()
}

// CreateCheckpoint creates or updates a sync checkpoint.
func (p *MSSQLPersister) CreateCheckpoint(userID, clientID string) (map[string]interface{}, error) {
	query := `
		MERGE checkpoints AS target
		USING (SELECT @user_id AS user_id, @client_id AS client_id) AS source
		ON target.user_id = source.user_id AND target.client_id = source.client_id
		WHEN MATCHED THEN
			UPDATE SET checkpoint = checkpoint + 1
		WHEN NOT MATCHED THEN
			INSERT (user_id, client_id, checkpoint)
			VALUES (@user_id, @client_id, 1)
		OUTPUT INSERTED.checkpoint;`

	var checkpoint int64
	err := p.db.QueryRowContext(context.Background(), query,
		sql.Named("user_id", userID),
		sql.Named("client_id", clientID)).Scan(&checkpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to create or update checkpoint: %w", err)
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
	table := "[" + strings.ReplaceAll(op.Table, "]", "]]") + "]"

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

		// Build columns, placeholders, and named parameters together to maintain order
		columns := make([]string, 0, len(withID))
		placeholders := make([]string, 0, len(withID))
		values := make([]interface{}, 0, len(withID))

		for k, v := range withID {
			col := "[" + strings.ReplaceAll(k, "]", "]]") + "]"
			columns = append(columns, col)
			placeholders = append(placeholders, "@"+k)
			values = append(values, sql.Named(k, v))
		}
		columnsJoined := strings.Join(columns, ", ")
		placeholdersJoined := strings.Join(placeholders, ", ")

		updateClauses := make([]string, 0, len(op.Data))
		for k := range op.Data {
			if k != "id" {
				col := "[" + strings.ReplaceAll(k, "]", "]]") + "]"
				updateClauses = append(updateClauses, fmt.Sprintf("%s = source.%s", col, col))
			}
		}

		updateClause := ""
		if len(updateClauses) > 0 {
			updateClause = fmt.Sprintf("WHEN MATCHED THEN UPDATE SET %s", strings.Join(updateClauses, ", "))
		}

		query := fmt.Sprintf(`
			MERGE %s AS target
			USING (VALUES (%s)) AS source (%s)
			ON target.[id] = source.[id]
			%s
			WHEN NOT MATCHED THEN
				INSERT (%s) VALUES (%s);`, table, placeholdersJoined, columnsJoined, updateClause, columnsJoined, placeholdersJoined)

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
		values := make([]interface{}, 0, len(data)+1)

		for k, v := range data {
			if k != "id" {
				col := "[" + strings.ReplaceAll(k, "]", "]]") + "]"
				updateClauses = append(updateClauses, fmt.Sprintf("%s = @%s", col, k))
				values = append(values, sql.Named(k, v))
			}
		}

		if len(updateClauses) == 0 {
			return "", nil, fmt.Errorf("no fields to update in PATCH operation")
		}

		values = append(values, sql.Named("id", id))

		query := fmt.Sprintf("UPDATE %s SET %s WHERE [id] = @id", table, strings.Join(updateClauses, ", "))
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

		query := fmt.Sprintf("DELETE FROM %s WHERE [id] = @id", table)
		return query, []interface{}{sql.Named("id", id)}, nil
	}

	return "", nil, fmt.Errorf("unsupported operation type: %s", op.Op)
}
