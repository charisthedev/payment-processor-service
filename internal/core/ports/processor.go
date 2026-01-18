package ports

import (
	"context"
	"github.com/charis/go-payment-processor/internal/core/domain"
)

type PaymentProcessor interface {
	Initialize(ctx context.Context, payment *domain.Payment) error
	Verify(ctx context.Context, payment *domain.Payment) error
}
