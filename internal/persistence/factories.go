package persistence

import (
	"fmt"

	"powersync-go-backend-todolist-demo/internal/persistence/types"

	"powersync-go-backend-todolist-demo/internal/persistence/mongodb"
	"powersync-go-backend-todolist-demo/internal/persistence/mssql"
	"powersync-go-backend-todolist-demo/internal/persistence/mysql"
	"powersync-go-backend-todolist-demo/internal/persistence/postgres"
)

// Factory is a function that creates a new Persistence instance.
type Factory func(uri string) (types.Persistence, error)

// GetFactory returns a persistence factory based on the database type.
func GetFactory(dbType string) (Factory, error) {
	switch dbType {
	case "mongodb":
		return mongodb.NewMongoPersister, nil
	case "postgres":
		return postgres.NewPostgresPersister, nil
	case "mysql":
		return mysql.NewMySQLPersister, nil
	case "mssql":
		return mssql.NewMSSQLPersister, nil
	default:
		return nil, fmt.Errorf("unsupported database type: %s", dbType)
	}
}
