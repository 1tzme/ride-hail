package server

import (
	"ride-hail/internal/pkg/shared"
	"ride-hail/pkg/uuid"
	"time"

	"github.com/gorilla/websocket"
)

type ClientList map[*Client]bool

type Client struct {
	id      uuid.UUID
	conn    *websocket.Conn
	manager *Manager

	egress chan shared.Event
}

var (
	pongWait     = 10 * time.Second
	pingInterval = (pongWait * 9) / 10
)

func NewClient(id uuid.UUID, conn *websocket.Conn, manager *Manager) *Client {
	return &Client{
		id:      id,
		conn:    conn,
		manager: manager,
		egress:  make(chan shared.Event),
	}
}
