package chat

import (
	"sync"
	"github.com/DangBK1412/backend/core-backend/internal/models"
)

type QuestionHub struct {
	mu      sync.RWMutex
	waiters map[uint]chan models.Message
}

var Hub = &QuestionHub{
	waiters: make(map[uint]chan models.Message),
}

func NewHub() *QuestionHub {
	return &QuestionHub{
		waiters: make(map[uint]chan models.Message),
	}
}

func (h *QuestionHub) CreateWaiter(sessionID uint) chan models.Message {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch := make(chan models.Message, 1)
	h.waiters[sessionID] = ch
	return ch
}

func (h *QuestionHub) RemoveWaiter(sessionID uint) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if ch, ok := h.waiters[sessionID]; ok {
		close(ch)
		delete(h.waiters, sessionID)
	}
}

func (h *QuestionHub) Notify(sessionID uint, msg models.Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if ch, ok := h.waiters[sessionID]; ok {
		// Dùng select để tránh block nếu channel đầy hoặc đã đóng
		select {
		case ch <- msg:
		default:
		}
	}
}