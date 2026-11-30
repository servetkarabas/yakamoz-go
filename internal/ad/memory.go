package ad

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/karabas/yakamoz/internal/uuid"
)

type MemoryRepository struct {
	mu   sync.RWMutex
	byID map[uuid.UUID]Request
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{byID: make(map[uuid.UUID]Request)}
}

func (r *MemoryRepository) Create(_ context.Context, value Request) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[value.ID] = value
	return nil
}

func (r *MemoryRepository) GetByID(_ context.Context, id uuid.UUID) (Request, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value, ok := r.byID[id]
	if !ok {
		return Request{}, ErrNotFound
	}
	return value, nil
}

func (r *MemoryRepository) List(_ context.Context, status Status) ([]Request, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	values := make([]Request, 0, len(r.byID))
	for _, value := range r.byID {
		if status == "" || value.Status == status {
			value.Logo = nil
			values = append(values, value)
		}
	}
	sort.Slice(values, func(i, j int) bool { return values[i].CreatedAt.After(values[j].CreatedAt) })
	return values, nil
}

func (r *MemoryRepository) SetStatus(_ context.Context, id uuid.UUID, status Status, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	value, ok := r.byID[id]
	if !ok {
		return ErrNotFound
	}
	value.Status, value.ReviewedAt = status, &at
	r.byID[id] = value
	return nil
}
