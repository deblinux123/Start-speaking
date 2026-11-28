package services

import (
	"context"
	"sync"
)

const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
)

type Message struct {
	Role    string
	Content string
}

type ChatMemory interface {
	Get(ctx context.Context, userID uint) ([]Message, error)
	Append(ctx context.Context, userID uint, msgs ...Message) error
	Clear(ctx context.Context, userID uint) error
}

// InMemoryChatMemory keeps the last N messages per user in RAM.
// Everything is lost on restart. This is only for the first version.
type InMemoryChatMemory struct {
	mu   sync.RWMutex
	data map[uint][]Message
	max  int
}

func NewInMemoryChatMemory(max int) *InMemoryChatMemory {
	if max < 2 {
		max = 2
	}
	return &InMemoryChatMemory{data: make(map[uint][]Message), max: max}
}

func (m *InMemoryChatMemory) Get(_ context.Context, userID uint) ([]Message, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	src := m.data[userID]
	out := make([]Message, len(src)) // copy, so callers cannot modify our slice
	copy(out, src)
	return out, nil
}

func (m *InMemoryChatMemory) Append(_ context.Context, userID uint, msgs ...Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	h := append(m.data[userID], msgs...)

	if len(h) > m.max {
		h = h[len(h)-m.max:]
	}
	// history must start with a user message, never with an orphan assistant reply
	if len(h) > 0 && h[0].Role == RoleAssistant {
		h = h[1:]
	}

	m.data[userID] = h
	return nil
}

func (m *InMemoryChatMemory) Clear(_ context.Context, userID uint) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, userID)
	return nil
}
