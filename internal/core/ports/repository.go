package ports

import (
	"context"
	"github.com/charis/go-payment-processor/internal/core/domain"
)

type PaymentRepository interface {
	Save(ctx context.Context, payment *domain.Payment) error
	Get(ctx context.Context, id string) (*domain.Payment, error)
}
