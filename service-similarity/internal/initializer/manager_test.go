package initializer

import (
	"context"
	"errors"
	"service-similarity/internal/config"
	repository2 "service-similarity/internal/database/repository"
	"sync"
	"testing"
	"time"
)

func TestWaitReadyTimeout(t *testing.T) {
	manager := NewInitializerManager(config.Config{})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	if err := manager.WaitReady(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("WaitReady() error = %v, want deadline exceeded", err)
	}
}

func TestWaitReadyReturnsInitError(t *testing.T) {
	manager := NewInitializerManager(config.Config{})
	wantErr := errors.New("db unavailable")
	manager.publishInitError(wantErr)

	if err := manager.WaitReady(context.Background()); !errors.Is(err, wantErr) {
		t.Fatalf("WaitReady() error = %v, want %v", err, wantErr)
	}
}

func TestWaitReadyPublishesRepositoriesSafely(t *testing.T) {
	manager := NewInitializerManager(config.Config{})

	manager.mu.Lock()
	manager.dataLibraryRepository = repository2.NewDataLibraryRepository(nil)
	manager.taskSimilarityRepository = repository2.NewTaskSimilarityRepository(nil)
	manager.mu.Unlock()
	manager.signalReady()

	if err := manager.WaitReady(context.Background()); err != nil {
		t.Fatalf("WaitReady() error = %v", err)
	}
	if manager.GetDataLibraryRepo() == nil || manager.GetTaskSimilarityRepo() == nil {
		t.Fatal("repositories should be visible after ready")
	}

	if err := manager.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if err := manager.WaitReady(context.Background()); err != nil {
		t.Fatalf("WaitReady() after Close of ready manager = %v, want nil", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				_ = manager.GetDataLibraryRepo()
				_ = manager.GetTaskSimilarityRepo()
				_ = manager.IsDBReady()
			}
		}()
	}
	wg.Wait()
}
