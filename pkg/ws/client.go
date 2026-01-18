package ws

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"ride-hail/pkg/uuid"

	"github.com/gorilla/websocket"
)

type ClientList map[*Client]bool

type Client struct {
	conn           *websocket.Conn
	manager        *Manager
	inbound        chan []byte
	outbound       chan []byte
	closeOnce      sync.Once
	id             uuid.UUID
	authenticated  bool
	authDeadline   time.Time
	authMutex      sync.RWMutex
}

var (
	pongWait         = 60 * time.Second
	pingInterval     = (pongWait * 9) / 10
	authTimeout      = 5 * time.Second // WebSocket authentication timeout
)

func NewClient(id uuid.UUID, conn *websocket.Conn, manager *Manager) *Client {
	return &Client{
		id:            id,
		conn:          conn,
		manager:       manager,
		inbound:       make(chan []byte),
		outbound:      make(chan []byte),
		authenticated: true, // Already authenticated via JWT middleware
		authDeadline:  time.Now().Add(authTimeout),
	}
}

// IsAuthenticated checks if the client is authenticated
func (c *Client) IsAuthenticated() bool {
	c.authMutex.RLock()
	defer c.authMutex.RUnlock()
	return c.authenticated
}

// SetAuthenticated marks the client as authenticated
func (c *Client) SetAuthenticated(auth bool) {
	c.authMutex.Lock()
	defer c.authMutex.Unlock()
	c.authenticated = auth
}

func (c *Client) readMessages() {
	defer func() {
		c.close()
	}()

	c.conn.SetReadLimit(512)
	if err := c.conn.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
		return
	}

	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	// Authentication timeout checker
	authTimer := time.NewTimer(authTimeout)
	defer authTimer.Stop()

	go func() {
		<-authTimer.C
		if !c.IsAuthenticated() {
			slog.Warn("Client authentication timeout", "client_id", c.id)
			c.close()
		}
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		slog.Debug("Received message from client", "message", string(message))
		if err != nil {
			slog.Info("Client disconnected", "client_id", c.id)
			return
		}
		if !c.IsAuthenticated() {
			slog.Warn("Unauthenticated client attempted to send message", "client_id", c.id)
			c.close()
			return
		}

		c.inbound <- message
	}
}

func (c *Client) writeMessages() {
	c.conn.WriteMessage(websocket.TextMessage,[]byte("connected"))
	ticker := time.NewTicker(pingInterval)
	defer func() {
		ticker.Stop()
		c.close()
	}()

	for {
		select {
		case event, ok := <-c.outbound:


			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))

			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte("conn shutting down"))
				return
			}

			fmt.Println("Sent message to client", "client_id", c.id, "message", string(event))

			if err := c.conn.WriteMessage(websocket.TextMessage, event); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(pingInterval))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) close() {
	c.closeOnce.Do(func() {
		close(c.outbound)
		close(c.inbound)
		_ = c.conn.Close()
		c.manager.removeClient(c.id)
	})
}
