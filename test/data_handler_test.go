package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"powersync-go-backend-todolist-demo/internal/handlers"
	"powersync-go-backend-todolist-demo/internal/persistence/types"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockPersister implements types.Persistence for testing without a real database
type MockPersister struct {
	DBType string
}

func (m *MockPersister) UpdateBatch(operations []types.BatchOperation) error {
	return nil
}

func (m *MockPersister) CreateCheckpoint(userID, clientID string) (map[string]interface{}, error) {
	return map[string]interface{}{"checkpoint": int64(1)}, nil
}

// Supported database types for testing
var dbTypes = []string{"postgres", "mysql", "mongodb", "mssql"}

func TestDataHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for _, dbType := range dbTypes {
		t.Run(dbType, func(t *testing.T) {
			persister := &MockPersister{DBType: dbType}
			handler := handlers.NewDataHandler(persister)

			t.Run("PUT", func(t *testing.T) {
				body, err := json.Marshal(map[string]interface{}{
					"table": "test_items",
					"data": map[string]interface{}{
						"id":          "put-test-1",
						"name":        "Test Item",
						"description": "Test Description",
						"status":      "active",
					},
				})
				require.NoError(t, err)

				req := httptest.NewRequest(http.MethodPut, "/api/data", bytes.NewBuffer(body))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()

				c, _ := gin.CreateTestContext(w)
				c.Request = req

				handler.PutEvent(c)

				assert.Equal(t, http.StatusOK, w.Code)
				var resp map[string]interface{}
				err = json.Unmarshal(w.Body.Bytes(), &resp)
				require.NoError(t, err)
				assert.Contains(t, resp["message"], "PUT completed")
			})

			t.Run("PATCH", func(t *testing.T) {
				body, err := json.Marshal(map[string]interface{}{
					"table": "test_items",
					"data": map[string]interface{}{
						"id":   "patch-test-1",
						"name": "Updated Name",
					},
				})
				require.NoError(t, err)

				req := httptest.NewRequest(http.MethodPatch, "/api/data", bytes.NewBuffer(body))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()

				c, _ := gin.CreateTestContext(w)
				c.Request = req

				handler.PatchEvent(c)

				assert.Equal(t, http.StatusOK, w.Code)
				var resp map[string]interface{}
				err = json.Unmarshal(w.Body.Bytes(), &resp)
				require.NoError(t, err)
				assert.Contains(t, resp["message"], "PATCH completed")
			})

			t.Run("DELETE", func(t *testing.T) {
				body, err := json.Marshal(map[string]interface{}{
					"table": "test_items",
					"data": map[string]interface{}{
						"id": "delete-test-1",
					},
				})
				require.NoError(t, err)

				req := httptest.NewRequest(http.MethodDelete, "/api/data", bytes.NewBuffer(body))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()

				c, _ := gin.CreateTestContext(w)
				c.Request = req

				handler.DeleteEvent(c)

				assert.Equal(t, http.StatusOK, w.Code)
				var resp map[string]interface{}
				err = json.Unmarshal(w.Body.Bytes(), &resp)
				require.NoError(t, err)
				assert.Contains(t, resp["message"], "DELETE completed")
			})

			t.Run("Checkpoint", func(t *testing.T) {
				body, err := json.Marshal(map[string]interface{}{
					"user_id":   "test-user",
					"client_id": "test-client",
				})
				require.NoError(t, err)

				req := httptest.NewRequest(http.MethodPut, "/api/data/checkpoint", bytes.NewBuffer(body))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()

				c, _ := gin.CreateTestContext(w)
				c.Request = req

				handler.PutCheckpoint(c)

				assert.Equal(t, http.StatusOK, w.Code)
				var resp map[string]interface{}
				err = json.Unmarshal(w.Body.Bytes(), &resp)
				require.NoError(t, err)
				assert.NotNil(t, resp["checkpoint"])
			})
		})
	}
}

func TestPostBatch(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for _, dbType := range dbTypes {
		t.Run(dbType, func(t *testing.T) {
			persister := &MockPersister{DBType: dbType}
			handler := handlers.NewDataHandler(persister)

			t.Run("PUT", func(t *testing.T) {
				body, err := json.Marshal(map[string]interface{}{
					"batch": []map[string]interface{}{{
						"op":    "PUT",
						"table": "test_items",
						"id":    "batch-put-1",
						"data": map[string]interface{}{
							"id":          "batch-put-1",
							"name":        "Batch PUT Item",
							"description": "Created via batch",
							"status":      "active",
						},
					}},
				})
				require.NoError(t, err)

				req := httptest.NewRequest(http.MethodPost, "/api/data", bytes.NewBuffer(body))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()

				c, _ := gin.CreateTestContext(w)
				c.Request = req

				handler.PostBatch(c)

				assert.Equal(t, http.StatusOK, w.Code)
			})

			t.Run("PATCH", func(t *testing.T) {
				body, err := json.Marshal(map[string]interface{}{
					"batch": []map[string]interface{}{{
						"op":    "PATCH",
						"table": "test_items",
						"id":    "batch-patch-1",
						"data": map[string]interface{}{
							"id":   "batch-patch-1",
							"name": "Patched Name",
						},
					}},
				})
				require.NoError(t, err)

				req := httptest.NewRequest(http.MethodPost, "/api/data", bytes.NewBuffer(body))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()

				c, _ := gin.CreateTestContext(w)
				c.Request = req

				handler.PostBatch(c)

				assert.Equal(t, http.StatusOK, w.Code)
			})

			t.Run("DELETE", func(t *testing.T) {
				body, err := json.Marshal(map[string]interface{}{
					"batch": []map[string]interface{}{{
						"op":    "DELETE",
						"table": "test_items",
						"id":    "batch-delete-1",
						"data": map[string]interface{}{
							"id": "batch-delete-1",
						},
					}},
				})
				require.NoError(t, err)

				req := httptest.NewRequest(http.MethodPost, "/api/data", bytes.NewBuffer(body))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()

				c, _ := gin.CreateTestContext(w)
				c.Request = req

				handler.PostBatch(c)

				assert.Equal(t, http.StatusOK, w.Code)
			})
		})
	}
}
