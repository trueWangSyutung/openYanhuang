package realtime

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/yanhuang/yanhuang/internal/cache"
)

const configEventsChannel = "yanhuang:config-events"

// ConfigEvent 配置变更事件，本地广播并可选通过 Redis Pub/Sub 同步到其他副本。
type ConfigEvent struct {
	Type        string    `json:"type"`
	ProjectID   uuid.UUID `json:"project_id"`
	Environment string    `json:"environment,omitempty"`
	ConfigGroup string    `json:"config_group"`
	Version     int       `json:"version"`
	ChangedKeys []string  `json:"changed_keys,omitempty"`
	Timestamp   string    `json:"timestamp"`
	Origin      string    `json:"origin,omitempty"`
}

type Hub struct {
	id        string
	cache     *cache.Cache
	upgrader  websocket.Upgrader
	mu        sync.RWMutex
	clients   map[string]map[string]*Client
	ctx       context.Context
	cancel    context.CancelFunc
	closeOnce sync.Once
}

type Client struct {
	id          string
	projectID   uuid.UUID
	environment string
	conn        *websocket.Conn
	send        chan []byte
	done        chan struct{}
	closeOnce   sync.Once
}

func NewHub(c *cache.Cache, allowedOrigins []string) *Hub {
	ctx, cancel := context.WithCancel(context.Background())
	h := &Hub{
		id:      uuid.NewString(),
		cache:   c,
		clients: make(map[string]map[string]*Client),
		ctx:     ctx,
		cancel:  cancel,
	}
	h.upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			if origin == "" {
				return true
			}
			for _, allowed := range allowedOrigins {
				if allowed == "*" || allowed == origin {
					return true
				}
			}
			return false
		},
	}
	if c.Enabled() {
		go h.subscribe()
	}
	return h
}

func (h *Hub) subscribe() {
	pubsub := h.cache.Client().Subscribe(h.ctx, configEventsChannel)
	defer func() {
		_ = pubsub.Close()
	}()

	ch := pubsub.Channel()
	for {
		select {
		case <-h.ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			var event ConfigEvent
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				continue
			}
			if event.Origin == h.id {
				continue
			}
			h.broadcast(event)
		}
	}
}

// Serve 升级 HTTP 连接并在连接期间处理读写心跳。
func (h *Hub) Serve(c *gin.Context, projectID uuid.UUID, environment string) error {
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return err
	}

	client := &Client{
		id:          uuid.NewString(),
		projectID:   projectID,
		environment: environment,
		conn:        conn,
		send:        make(chan []byte, 64),
		done:        make(chan struct{}),
	}
	h.register(client)

	go client.writePump()
	client.readPump()
	h.unregister(client)
	return nil
}

func (h *Hub) register(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	key := client.projectID.String() + ":" + client.environment
	if _, ok := h.clients[key]; !ok {
		h.clients[key] = make(map[string]*Client)
	}
	h.clients[key][client.id] = client
}

func (h *Hub) unregister(client *Client) {
	h.mu.Lock()
	key := client.projectID.String() + ":" + client.environment
	if clients, ok := h.clients[key]; ok {
		delete(clients, client.id)
		if len(clients) == 0 {
			delete(h.clients, key)
		}
	}
	h.mu.Unlock()
	client.close()
}

func (h *Hub) broadcast(event ConfigEvent) {
	data, err := json.Marshal(event)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	projectKey := event.ProjectID.String() + ":"
	for key, clients := range h.clients {
		if event.Environment != "" {
			if key != projectKey+event.Environment {
				continue
			}
		} else if len(key) <= len(projectKey) || key[:len(projectKey)] != projectKey {
			continue
		}
		for _, client := range clients {
			select {
			case client.send <- data:
			default:
			}
		}
	}
}

// NotifyConfigChange 广播配置变更；environment 为空表示项目下全部环境。
func (h *Hub) NotifyConfigChange(projectID uuid.UUID, environment string, groupCode string, version int, changedKeys []string) {
	if h == nil {
		return
	}
	event := ConfigEvent{
		Type:        "config_updated",
		ProjectID:   projectID,
		Environment: environment,
		ConfigGroup: groupCode,
		Version:     version,
		ChangedKeys: changedKeys,
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
		Origin:      h.id,
	}

	h.broadcast(event)

	if h.cache.Enabled() {
		data, err := json.Marshal(event)
		if err != nil {
			return
		}
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if err := h.cache.Publish(ctx, configEventsChannel, data); err != nil {
				log.Printf("Warning: failed to publish config event to Redis: %v", err)
			}
		}()
	}
}

func (h *Hub) Close() {
	h.closeOnce.Do(func() {
		h.cancel()
		h.mu.Lock()
		clients := make([]*Client, 0)
		for _, group := range h.clients {
			for _, client := range group {
				clients = append(clients, client)
			}
		}
		h.clients = make(map[string]map[string]*Client)
		h.mu.Unlock()
		for _, client := range clients {
			client.close()
		}
	})
}

func (c *Client) close() {
	c.closeOnce.Do(func() {
		close(c.done)
		_ = c.conn.Close()
	})
}

func (c *Client) readPump() {
	defer c.close()
	c.conn.SetReadLimit(1024)
	_ = c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	})
	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			return
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.close()
	}()

	for {
		select {
		case message := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case <-c.done:
			return
		}
	}
}
