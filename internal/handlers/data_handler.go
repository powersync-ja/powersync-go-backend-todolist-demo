package handlers

import (
	"fmt"
	"net/http"

	"powersync-go-backend-todolist-demo/internal/persistence/types"

	"github.com/gin-gonic/gin"
)

// DataHandler handles all data-related API requests.
type DataHandler struct {
	persistence types.Persistence
}

// NewDataHandler creates a new DataHandler.
func NewDataHandler(p types.Persistence) *DataHandler {
	return &DataHandler{
		persistence: p,
	}
}

// BatchRequest defines the expected structure for batch operations.
type BatchRequest struct {
	Batch []types.BatchOperation `json:"batch" binding:"required"`
}

// SingleEventRequest defines the structure for single data modification events.
type SingleEventRequest struct {
	Table string                 `json:"table" binding:"required"`
	Data  map[string]interface{} `json:"data" binding:"required"`
}

// CheckpointRequest defines the structure for creating a checkpoint.
type CheckpointRequest struct {
	UserID   string `json:"user_id"`
	ClientID string `json:"client_id"`
}

// PostBatch handles a batch of database operations.
func (h *DataHandler) PostBatch(c *gin.Context) {
	var req BatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid body provided"})
		return
	}

	if err := h.persistence.UpdateBatch(req.Batch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": fmt.Sprintf("Request failed: %s", err.Error())})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Batch completed"})
}

// PutEvent handles a single PUT event.
func (h *DataHandler) PutEvent(c *gin.Context) {
	var req SingleEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid body provided"})
		return
	}

	id, _ := req.Data["id"].(string)
	batch := []types.BatchOperation{{
		Op:    "PUT",
		Table: req.Table,
		ID:    id,
		Data:  req.Data,
	}}

	if err := h.persistence.UpdateBatch(batch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": fmt.Sprintf("Request failed: %s", err.Error())})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("PUT completed for %s", req.Table)})
}

// PutCheckpoint creates a new checkpoint for a user.
func (h *DataHandler) PutCheckpoint(c *gin.Context) {
	var req CheckpointRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid body provided"})
		return
	}

	userID := req.UserID
	if userID == "" {
		userID = "UserID"
	}

	clientID := req.ClientID
	if clientID == "" {
		clientID = "1"
	}

	checkpoint, err := h.persistence.CreateCheckpoint(userID, clientID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": fmt.Sprintf("Request failed: %s", err.Error())})
		return
	}

	c.JSON(http.StatusOK, gin.H{"checkpoint": checkpoint})
}

// PatchEvent handles a single PATCH event.
func (h *DataHandler) PatchEvent(c *gin.Context) {
	var req SingleEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid body provided"})
		return
	}

	id, _ := req.Data["id"].(string)
	batch := []types.BatchOperation{{
		Op:    "PATCH",
		Table: req.Table,
		ID:    id,
		Data:  req.Data,
	}}

	if err := h.persistence.UpdateBatch(batch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": fmt.Sprintf("Request failed: %s", err.Error())})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("PATCH completed for %s", req.Table)})
}

// DeleteEvent handles a single DELETE event.
func (h *DataHandler) DeleteEvent(c *gin.Context) {
	var req SingleEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid body provided"})
		return
	}

	if req.Data["id"] == nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid body provided, expected data.id"})
		return
	}

	id, _ := req.Data["id"].(string)
	batch := []types.BatchOperation{{
		Op:    "DELETE",
		Table: req.Table,
		ID:    id,
		Data:  req.Data,
	}}

	if err := h.persistence.UpdateBatch(batch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": fmt.Sprintf("Request failed: %s", err.Error())})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("DELETE completed for %s %v", req.Table, req.Data["id"])})
}
