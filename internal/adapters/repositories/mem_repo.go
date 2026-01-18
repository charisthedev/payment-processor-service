package repositories

import (
	"context"
	"sync"
	"github.com/charis/go-payment-processor/internal/core/domain"
)

type MemRepository struct {
	store map[string]*domain.Payment
	mu    sync.RWMutex
}

func NewMemRepository() *MemRepository {
	return &MemRepository{
		store: make(map[string]*domain.Payment),
	}
}

func (r *MemRepository) Save(ctx context.Context, payment *domain.Payment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[payment.ID] = payment
	return nil
}

func (r *MemRepository) Get(ctx context.Context, id string) (*domain.Payment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if p, ok := r.store[id]; ok {
		return p, nil
	}
	return nil, domain.ErrPaymentNotFound
}
