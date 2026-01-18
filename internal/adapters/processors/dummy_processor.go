package processors

import (
	"context"
	"log"
	
	"github.com/charis/go-payment-processor/internal/core/domain"
)

type DummyProcessor struct{}

func NewDummyProcessor() *DummyProcessor {
	return &DummyProcessor{}
}

func (p *DummyProcessor) Initialize(ctx context.Context, payment *domain.Payment) error {
	log.Printf("Initializing payment %s with amount %.2f via DummyProcessor", payment.ID, payment.Amount)
	payment.Processing()
	// Simulate external call
	return nil
}

func (p *DummyProcessor) Verify(ctx context.Context, payment *domain.Payment) error {
	log.Printf("Verifying payment %s via DummyProcessor", payment.ID)
	// In a real scenario, we would call the provider API to check status.
	// Here we simulate a success.
	payment.Succeed()
	return nil
}
