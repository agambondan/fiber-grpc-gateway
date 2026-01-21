package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

//go:generate go run github.com/vektra/mockery/v2@v2.43.2 --name Store --dir . --output ../../../mocks --outpkg mocks

// Store persists RPC request/response payloads.
type Store interface {
	SaveCall(ctx context.Context, service, method string, request, response any) error
	Ping(ctx context.Context) error
	Close() error
}

// NoopStore is a safe default when persistence is not needed.
type NoopStore struct{}

// NewNoopStore returns a no-op store.
func NewNoopStore() *NoopStore {
	return &NoopStore{}
}

func (n *NoopStore) SaveCall(ctx context.Context, service, method string, request, response any) error {
	_ = ctx
	_ = service
	_ = method
	_ = request
	_ = response
	return nil
}

func (n *NoopStore) Ping(ctx context.Context) error {
	_ = ctx
	return nil
}

func (n *NoopStore) Close() error {
	return nil
}

// Call captures a stored RPC call.
type Call struct {
	Service  string
	Method   string
	Request  any
	Response any
}

// MemoryStore keeps RPC calls in memory.
type MemoryStore struct {
	mu    sync.Mutex
	calls []Call
}

// NewMemoryStore returns an in-memory store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{}
}

func (m *MemoryStore) SaveCall(ctx context.Context, service, method string, request, response any) error {
	_ = ctx
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = append(m.calls, Call{
		Service:  service,
		Method:   method,
		Request:  request,
		Response: response,
	})
	return nil
}

func (m *MemoryStore) Ping(ctx context.Context) error {
	_ = ctx
	return nil
}

func (m *MemoryStore) Close() error {
	return nil
}

// Calls returns a snapshot of recorded calls.
func (m *MemoryStore) Calls() []Call {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Call, len(m.calls))
	copy(out, m.calls)
	return out
}

// SQLiteStore stores RPC calls in sqlite.
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore opens a sqlite database and prepares the schema.
func NewSQLiteStore(dsn string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	store := &SQLiteStore{db: db}
	if err := store.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

// Close releases the sqlite connection.
func (s *SQLiteStore) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

// Ping checks database connectivity.
func (s *SQLiteStore) Ping(ctx context.Context) error {
	if s.db == nil {
		return nil
	}
	return s.db.PingContext(ctx)
}

// SaveCall writes an RPC call to sqlite.
func (s *SQLiteStore) SaveCall(ctx context.Context, service, method string, request, response any) error {
	if s.db == nil {
		return nil
	}
	reqJSON, err := json.Marshal(request)
	if err != nil {
		return err
	}
	respJSON, err := json.Marshal(response)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(
		ctx,
		`INSERT INTO rpc_calls (service, method, request_json, response_json, created_at)
VALUES (?, ?, ?, ?, ?)`,
		service,
		method,
		string(reqJSON),
		string(respJSON),
		time.Now().UTC().Format(time.RFC3339Nano),
	)
	return err
}

func (s *SQLiteStore) migrate() error {
	if s.db == nil {
		return nil
	}
	_, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS rpc_calls (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  service TEXT NOT NULL,
  method TEXT NOT NULL,
  request_json TEXT NOT NULL,
  response_json TEXT NOT NULL,
  created_at TEXT NOT NULL
)`)
	return err
}
