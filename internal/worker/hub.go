package worker

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"github.com/qlytt/qlytt/api/protocol"
	"github.com/qlytt/qlytt/internal/domain"
	"github.com/qlytt/qlytt/internal/metrics"
	"github.com/qlytt/qlytt/internal/queue"
)

type Hub struct {
	queue       *queue.Service
	metrics     *metrics.Metrics
	log         *slog.Logger
	lease       time.Duration
	maxResult   int64
	upgrader    websocket.Upgrader
	mu          sync.RWMutex
	clients     map[*client]struct{}
	assignments map[string]*client
}

type client struct {
	hub         *Hub
	conn        *websocket.Conn
	send        chan protocol.Envelope
	trigger     chan struct{}
	done        chan struct{}
	closeOnce   sync.Once
	mu          sync.Mutex
	registered  bool
	workerID    string
	queue       string
	concurrency int
	available   int
	active      map[string]domain.Job
	connectedAt time.Time
}

type Snapshot struct {
	ID          string    `json:"id"`
	Queue       string    `json:"queue"`
	Concurrency int       `json:"concurrency"`
	Available   int       `json:"available"`
	Active      int       `json:"active"`
	ConnectedAt time.Time `json:"connectedAt"`
}

func NewHub(q *queue.Service, m *metrics.Metrics, lease time.Duration, maxResult int64, log *slog.Logger) *Hub {
	return &Hub{
		queue: q, metrics: m, lease: lease, maxResult: maxResult, log: log,
		clients: make(map[*client]struct{}), assignments: make(map[string]*client),
		upgrader: websocket.Upgrader{
			ReadBufferSize: 4096, WriteBufferSize: 4096,
			CheckOrigin: func(*http.Request) bool { return true },
		},
	}
}

func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	c := &client{
		hub: h, conn: conn, send: make(chan protocol.Envelope, 1024),
		trigger: make(chan struct{}, 1), done: make(chan struct{}), active: make(map[string]domain.Job), connectedAt: time.Now().UTC(),
	}
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
	h.metrics.WorkerJoined()
	go c.writeLoop()
	go c.readLoop(context.Background())
}

func (h *Hub) Snapshots() []Snapshot {
	h.mu.RLock()
	clients := make([]*client, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
	}
	h.mu.RUnlock()
	result := make([]Snapshot, 0, len(clients))
	for _, c := range clients {
		c.mu.Lock()
		if c.registered {
			result = append(result, Snapshot{ID: c.workerID, Queue: c.queue, Concurrency: c.concurrency, Available: c.available, Active: len(c.active), ConnectedAt: c.connectedAt})
		}
		c.mu.Unlock()
	}
	return result
}

func (h *Hub) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			h.closeAll()
			return
		case <-ticker.C:
			h.Notify()
		}
	}
}

func (h *Hub) Notify() {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		c.wake()
	}
}

func (h *Hub) Cancel(job domain.Job) {
	h.mu.RLock()
	c := h.assignments[job.ID]
	h.mu.RUnlock()
	if c == nil {
		return
	}
	c.sendData("job.cancel", protocol.Cancel{JobID: job.ID, Attempt: job.Attempt, LeaseToken: job.LeaseToken})
}

func (h *Hub) closeAll() {
	h.mu.RLock()
	clients := make([]*client, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
	}
	h.mu.RUnlock()
	for _, c := range clients {
		_ = c.conn.WriteControl(websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseGoingAway, "server shutting down"), time.Now().Add(time.Second))
		_ = c.conn.Close()
	}
}

func (c *client) readLoop(ctx context.Context) {
	defer c.close()
	c.conn.SetReadLimit(c.hub.maxResult + 64*1024)
	_ = c.conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	})
	for {
		var message protocol.Envelope
		if err := c.conn.ReadJSON(&message); err != nil {
			return
		}
		if message.Version != protocol.Version || message.MessageID == "" {
			c.sendError(message.MessageID, "invalid_envelope", "supported version and messageId are required")
			continue
		}
		if err := c.handle(ctx, message); err != nil {
			code := "invalid_message"
			if errors.Is(err, domain.ErrStaleLease) {
				code = "stale_lease"
			}
			c.sendError(message.MessageID, code, err.Error())
		}
	}
}

func (c *client) writeLoop() {
	defer c.close()
	ping := time.NewTicker(30 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-c.done:
			return
		case message, ok := <-c.send:
			if !ok {
				return
			}
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteJSON(message); err != nil {
				return
			}
		case <-c.trigger:
			c.dispatch()
		case <-ping.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *client) handle(ctx context.Context, message protocol.Envelope) error {
	switch message.Type {
	case "worker.register":
		var data protocol.Register
		if err := json.Unmarshal(message.Data, &data); err != nil {
			return err
		}
		if data.WorkerID == "" || data.Queue == "" || data.Concurrency < 1 || data.Concurrency > 1000 {
			return errors.New("workerId, queue, and concurrency between 1 and 1000 are required")
		}
		c.mu.Lock()
		c.registered, c.workerID, c.queue = true, data.WorkerID, data.Queue
		c.concurrency, c.available = data.Concurrency, 0
		c.mu.Unlock()
		c.ack(message.MessageID, "worker.registered", protocol.Hello{ServerTime: time.Now().UTC(), LeaseDuration: c.hub.lease.String()})
		return nil
	case "worker.capacity":
		var data protocol.Capacity
		if err := json.Unmarshal(message.Data, &data); err != nil {
			return err
		}
		c.mu.Lock()
		if !c.registered {
			c.mu.Unlock()
			return errors.New("worker must register first")
		}
		if data.Available < 0 || data.Available > c.concurrency {
			c.mu.Unlock()
			return errors.New("capacity is outside worker concurrency")
		}
		c.available = data.Available
		c.mu.Unlock()
		c.ack(message.MessageID, "ack", protocol.Ack{RefMessageID: message.MessageID})
		c.wake()
		return nil
	case "job.start":
		c.ack(message.MessageID, "ack", protocol.Ack{RefMessageID: message.MessageID})
		return nil
	case "lease.renew":
		var data protocol.LeaseRenew
		if err := json.Unmarshal(message.Data, &data); err != nil {
			return err
		}
		_, err := c.hub.queue.Renew(ctx, message.MessageID, c.workerID, data.Jobs)
		if err == nil {
			c.ack(message.MessageID, "ack", protocol.Ack{RefMessageID: message.MessageID})
		}
		return err
	case "job.complete":
		var data protocol.JobEvent
		if err := json.Unmarshal(message.Data, &data); err != nil {
			return err
		}
		if int64(len(data.Result)) > c.hub.maxResult {
			return errors.New("job result exceeds configured limit")
		}
		_, err := c.hub.queue.Complete(ctx, message.MessageID, c.workerID, data.JobID, data.Attempt, data.LeaseToken, data.Result)
		if err != nil {
			return err
		}
		c.release(data.JobID)
		c.hub.metrics.JobCompleted()
		c.ack(message.MessageID, "ack", protocol.Ack{RefMessageID: message.MessageID})
		c.wake()
		return nil
	case "job.fail":
		var data protocol.JobEvent
		if err := json.Unmarshal(message.Data, &data); err != nil {
			return err
		}
		_, _, err := c.hub.queue.Fail(ctx, message.MessageID, c.workerID, data.JobID, data.Attempt, data.LeaseToken, data.Error)
		if err != nil {
			return err
		}
		c.release(data.JobID)
		c.hub.metrics.JobFailed()
		c.ack(message.MessageID, "ack", protocol.Ack{RefMessageID: message.MessageID})
		c.wake()
		return nil
	default:
		return errors.New("unsupported message type")
	}
}

func (c *client) dispatch() {
	for {
		c.mu.Lock()
		if !c.registered || c.available <= 0 {
			c.mu.Unlock()
			return
		}
		c.available--
		queueName, workerID := c.queue, c.workerID
		c.mu.Unlock()

		job, err := c.hub.queue.Claim(context.Background(), queueName, workerID)
		if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrConflict) {
			c.mu.Lock()
			c.available++
			c.mu.Unlock()
			return
		}
		if err != nil {
			c.mu.Lock()
			c.available++
			c.mu.Unlock()
			c.hub.log.Error("job claim failed", "worker_id", workerID, "error", err)
			return
		}
		c.mu.Lock()
		c.active[job.ID] = job
		c.mu.Unlock()
		c.hub.mu.Lock()
		c.hub.assignments[job.ID] = c
		c.hub.mu.Unlock()
		c.hub.metrics.JobClaimed()
		c.sendData("job.assign", protocol.Assignment{Job: job})
	}
}

func (c *client) release(jobID string) {
	c.mu.Lock()
	if _, ok := c.active[jobID]; ok {
		delete(c.active, jobID)
		if c.available < c.concurrency {
			c.available++
		}
	}
	c.mu.Unlock()
	c.hub.mu.Lock()
	delete(c.hub.assignments, jobID)
	c.hub.mu.Unlock()
}

func (c *client) close() {
	c.closeOnce.Do(func() {
		close(c.done)
		_ = c.conn.Close()
		c.hub.mu.Lock()
		delete(c.hub.clients, c)
		for id, assigned := range c.hub.assignments {
			if assigned == c {
				delete(c.hub.assignments, id)
			}
		}
		c.hub.mu.Unlock()
		c.hub.metrics.WorkerLeft()
	})
}

func (c *client) wake() {
	select {
	case c.trigger <- struct{}{}:
	default:
	}
}

func (c *client) ack(ref, messageType string, data any) {
	c.sendDataWithID(ref, messageType, data)
}

func (c *client) sendError(ref, code, message string) {
	c.sendDataWithID(ref, "error", protocol.Error{Code: code, Message: message})
}

func (c *client) sendData(messageType string, data any) {
	c.sendDataWithID(newMessageID(), messageType, data)
}

func (c *client) sendDataWithID(messageID, messageType string, data any) {
	body, _ := json.Marshal(data)
	select {
	case c.send <- protocol.Envelope{Type: messageType, Version: protocol.Version, MessageID: messageID, Data: body}:
	case <-c.done:
	default:
		_ = c.conn.Close()
	}
}

func newMessageID() string { return time.Now().UTC().Format("20060102T150405.000000000") }
