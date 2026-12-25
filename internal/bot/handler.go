package bot

import (
	"context"
	"sync"
)

type Handler struct {
	wg        sync.WaitGroup
	semaphore chan struct{}
	mu        sync.Mutex
	stopping  bool
	taskCtx   context.Context
}

func NewHandler(taskCtx context.Context) *Handler {
	return &Handler{
		semaphore: make(chan struct{}, 3),
		taskCtx:   taskCtx,
	}
}

func (h *Handler) Wait() {
	h.wg.Wait()
}

func (h *Handler) Stop() {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.stopping = true
}

func (h *Handler) tryStartTask() bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.stopping {
		return false
	}

	h.wg.Add(1)
	return true
}

func (h *Handler) tryAcquireSlot() bool {
	select {
	case h.semaphore <- struct{}{}:
		return true
	default:
		return false
	}
}

func (h *Handler) releaseSlot() {
	<-h.semaphore
}
