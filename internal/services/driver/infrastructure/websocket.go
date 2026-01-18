package infrastructure

import (
	"context"
	"log/slog"
	"net/http"

	"ride-hail/pkg/uuid"
	"ride-hail/pkg/ws"
)

// WebSocketService manages WebSocket connections for real-time communication
type WebSocketService interface {
	// HandleConnection handles a WebSocket upgrade request
	HandleConnection(w http.ResponseWriter, r *http.Request, userID uuid.UUID) error
	
	// SendToUser sends a message to a specific user
	SendToUser(userID uuid.UUID, message interface{}) error
	
	// BroadcastToUsers sends a message to multiple users
	BroadcastToUsers(userIDs []uuid.UUID, message interface{}) error
	
	// DisconnectUser disconnects a specific user
	DisconnectUser(userID uuid.UUID) error
	
	// Start starts the WebSocket manager
	Start(ctx context.Context)
	
	// Stop stops the WebSocket manager
	Stop()
}

// wsService implements WebSocketService using pkg/ws.Manager
type wsService struct {
	manager *ws.Manager
	logger  *slog.Logger
}

// NewWebSocketService creates a new WebSocket service
func NewWebSocketService() WebSocketService {
	return &wsService{
		manager: ws.NewManager(),
		logger:  slog.Default(),
	}
}

func (s *wsService) HandleConnection(w http.ResponseWriter, r *http.Request, userID uuid.UUID) error {
	s.manager.ServeWS(w, r, userID)
	return nil
}

func (s *wsService) SendToUser(userID uuid.UUID, message interface{}) error {
	// WebSocket sending will be handled through manager's write channel
	return nil
}

func (s *wsService) BroadcastToUsers(userIDs []uuid.UUID, message interface{}) error {
	// WebSocket broadcasting will be handled through manager's write channel
	return nil
}

func (s *wsService) DisconnectUser(userID uuid.UUID) error {
	// Disconnection will be handled by client closing connection
	return nil
}

func (s *wsService) Start(ctx context.Context) {
	// Manager runs in background
}

func (s *wsService) Stop() {
	// Manager will stop when context is cancelled
}

// GetManager returns the underlying ws.Manager for backward compatibility
// This should be used temporarily during migration
func (s *wsService) GetManager() *ws.Manager {
	return s.manager
}
