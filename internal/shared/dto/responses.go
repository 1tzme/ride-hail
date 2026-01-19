package dto

import (
	"time"

	"ride-hail/pkg/uuid"
)

// BaseResponse provides common response fields
type BaseResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

// StatusChangeResponse represents a response for status change operations
type StatusChangeResponse struct {
	BaseResponse
	EntityID   uuid.UUID `json:"entity_id"`
	EntityType string    `json:"entity_type"`
	OldStatus  string    `json:"old_status,omitempty"`
	NewStatus  string    `json:"new_status"`
	Timestamp  time.Time `json:"timestamp"`
}

// OperationResponse represents a generic operation result
type OperationResponse struct {
	BaseResponse
	OperationID   string                 `json:"operation_id,omitempty"`
	Data          map[string]interface{} `json:"data,omitempty"`
	ExecutedAt    time.Time              `json:"executed_at"`
}

// SessionResponse represents a session-related response
type SessionResponse struct {
	BaseResponse
	SessionID     uuid.UUID              `json:"session_id"`
	Status        string                 `json:"status"`
	StartedAt     *time.Time             `json:"started_at,omitempty"`
	EndedAt       *time.Time             `json:"ended_at,omitempty"`
	Summary       map[string]interface{} `json:"summary,omitempty"`
}

// LocationResponse represents a location update response
type LocationResponse struct {
	BaseResponse
	LocationID uuid.UUID `json:"location_id"`
	EntityID   uuid.UUID `json:"entity_id"`
	Latitude   float64   `json:"latitude"`
	Longitude  float64   `json:"longitude"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// EntityCreatedResponse represents a response when an entity is created
type EntityCreatedResponse struct {
	BaseResponse
	EntityID   uuid.UUID `json:"entity_id"`
	EntityType string    `json:"entity_type"`
	CreatedAt  time.Time `json:"created_at"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
	Details string `json:"details,omitempty"`
}

// PaginatedResponse provides pagination information
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalItems int64       `json:"total_items"`
	TotalPages int         `json:"total_pages"`
}

// NewSuccessResponse creates a simple success response
func NewSuccessResponse(message string) BaseResponse {
	return BaseResponse{
		Success: true,
		Message: message,
	}
}

// NewErrorResponse creates an error response
func NewErrorResponse(error, code, details string) ErrorResponse {
	return ErrorResponse{
		Success: false,
		Error:   error,
		Code:    code,
		Details: details,
	}
}

// NewStatusChangeResponse creates a status change response
func NewStatusChangeResponse(entityID uuid.UUID, entityType, oldStatus, newStatus string) StatusChangeResponse {
	return StatusChangeResponse{
		BaseResponse: BaseResponse{Success: true, Message: "Status updated successfully"},
		EntityID:     entityID,
		EntityType:   entityType,
		OldStatus:    oldStatus,
		NewStatus:    newStatus,
		Timestamp:    time.Now().UTC(),
	}
}
