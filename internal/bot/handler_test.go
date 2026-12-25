package bot

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestTryStartTask(t *testing.T) {
	h := NewHandler(context.Background())

	if !h.tryStartTask() {
		t.Fatal("expected task to be accepted")
	}

	h.wg.Done()

}

func TestStop(t *testing.T) {
	h := NewHandler(context.Background())

	h.Stop()

	if h.tryStartTask() {
		t.Fatal("expected task to be rejected after stop")
	}
}

func TestWait(t *testing.T) {
	h := NewHandler(context.Background())

	if !h.tryStartTask() {
		t.Fatal("expected task to be accepted")
	}

	done := make(chan struct{})

	go func() {
		h.Wait()
		close(done)
	}()

	select {
	case <-done:
		t.Fatal("Wait returned before task completed")
	case <-time.After(50 * time.Millisecond):
	}

	h.wg.Done()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Wait did not return after task completed")
	}
}

func TestSemaphore(t *testing.T) {
	h := NewHandler(context.Background())

	for i := 1; i <= 3; i++ {
		if !h.tryAcquireSlot() {
			t.Fatalf("failed to acquire slot %d", i)
		}
	}

	if h.tryAcquireSlot() {
		t.Fatal("expected fourth slot to be rejected")
	}

	h.releaseSlot()

	if !h.tryAcquireSlot() {
		t.Fatal("expected to acquire slot after release")
	}
}

func TestConcurrentStop(t *testing.T) {
	h := NewHandler(context.Background())

	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			if h.tryStartTask() {
				h.wg.Done()
			}
		}()
	}

	h.Stop()
	wg.Wait()

	result := h.tryStartTask()

	t.Logf("Результат после остановки: %t", result)

	if result {
		t.Fatal("expected task to be rejected after stop")
	}
}
