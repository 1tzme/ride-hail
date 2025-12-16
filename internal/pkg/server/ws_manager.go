package server

import (
	"context"
	"log/slog"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"

	"ride-hail/pkg/uuid"
)

var (
	upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin:     func(r *http.Request) bool { return true },
	}
)

type Manager struct {
	clients      map[uuid.UUID]*Client
	mu           sync.Mutex
	wg           sync.WaitGroup
	read         chan []byte
	write        chan ResponseWs
	ctx          context.Context
	cancel       context.CancelFunc
	shutdownOnce sync.Once
}

func NewManager(jwtSecret string) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	return &Manager{
		clients: make(map[uuid.UUID]*Client),
		wg:      sync.WaitGroup{},
		read:    make(chan []byte),
		write:   make(chan ResponseWs),
		ctx:     ctx,
		cancel:  cancel,
	}
}

func (m *Manager) addClient(c *Client) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.clients[c.id] = c
}

func (m *Manager) removeClient(c uuid.UUID) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.clients, c)
}

func (m *Manager) Shutdown() {
	m.shutdownOnce.Do(func() {
		if m.cancel != nil {
			m.cancel()
		}

		m.mu.Lock()
		for _, client := range m.clients {
			client.close()
		}
		m.mu.Unlock()

		m.wg.Wait()

		close(m.read)
	})
}

func (m *Manager) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("failed to upgrade connection"))
		return
	}
	client := NewClient(uuid.New(), conn, m)
	m.addClient(client)
	m.wg.Add(3)
	go func() {
		defer m.wg.Done()
		client.readMessages()
	}()
	go func() {
		defer m.wg.Done()
		client.writeMessages()
	}()
	go func() {
		defer m.wg.Done()
		for message := range client.inbound {
			m.read <- message
		}
	}()
}

type ResponseWs struct {
	ConsumerID uuid.UUID
	Payload    []byte
}

func (m *Manager) StartWrite(ctx context.Context) {
	m.mu.Lock()
	if ctx == nil {
		ctx = context.Background()
	}

	m.ctx, m.cancel = context.WithCancel(ctx)
	m.mu.Unlock()

	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		for {
			select {
			case <-m.ctx.Done():
				return
			case message, ok := <-m.write:
				if !ok {
					return
				}
				m.mu.Lock()
				client, exists := m.clients[message.ConsumerID]
				m.mu.Unlock()
				if exists {
					select {
					case client.outbound <- message.Payload:
					default:
						slog.Warn("Client outbound channel full", "client_id", message.ConsumerID)
					}
				} else {
					slog.Warn("Client not found for message", "client_id", message.ConsumerID)
				}
			}
		}
	}()
}

func (m *Manager) ReadChannel() <-chan []byte {
	return m.read
}

func (m *Manager) WriteChannel() chan<- ResponseWs {
	return m.write
}

// Shutdown closes all WebSocket connections gracefully
func (m *Manager) Shutdown() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	for conn := range m.clients {
		conn.Close()
	}
	m.clients = make(map[*websocket.Conn]bool)
	return nil
}
