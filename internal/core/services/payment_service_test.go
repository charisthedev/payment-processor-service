package services

import (
	"context"
	"testing"

	"github.com/charis/go-payment-processor/internal/core/domain"
)

// FakeRepository is a mock implementation of ports.PaymentRepository for testing
type FakeRepository struct {
	store map[string]*domain.Payment
}

func (r *FakeRepository) Save(ctx context.Context, payment *domain.Payment) error {
	if r.store == nil {
		r.store = make(map[string]*domain.Payment)
	}
	r.store[payment.ID] = payment
	return nil
}

func (r *FakeRepository) Get(ctx context.Context, id string) (*domain.Payment, error) {
	if p, ok := r.store[id]; ok {
		return p, nil
	}
	return nil, domain.ErrPaymentNotFound
}

// FakeProcessor is a mock implementation of ports.PaymentProcessor for testing
type FakeProcessor struct{}

func (p *FakeProcessor) Initialize(ctx context.Context, payment *domain.Payment) error {
	payment.Processing()
	return nil
}

func (p *FakeProcessor) Verify(ctx context.Context, payment *domain.Payment) error {
	payment.Succeed()
	return nil
}

func TestPaymentService_InitializePayment(t *testing.T) {
	repo := &FakeRepository{}
	processor := &FakeProcessor{}
	svc := NewPaymentService(repo, processor)

	payment, err := svc.InitializePayment(context.Background(), 100.0, "USD")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if payment.Status != domain.PaymentStatusProcessing {
		t.Errorf("expected status PROCESSING, got %s", payment.Status)
	}

	if payment.Amount != 100.0 {
		t.Errorf("expected amount 100.0, got %f", payment.Amount)
	}

	savedPayment, err := repo.Get(context.Background(), payment.ID)
	if err != nil {
		t.Fatalf("expected to find payment in repo, got error %v", err)
	}
	if savedPayment.ID != payment.ID {
		t.Errorf("expected saved payment ID to match")
	}
}

func TestPaymentService_VerifyPayment(t *testing.T) {
	repo := &FakeRepository{}
	processor := &FakeProcessor{}
	svc := NewPaymentService(repo, processor)

	// Setup initial payment
	payment, _ := svc.InitializePayment(context.Background(), 50.0, "EUR")

	// Verify
	verifiedPayment, err := svc.VerifyPayment(context.Background(), payment.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if verifiedPayment.Status != domain.PaymentStatusSucceeded {
		t.Errorf("expected status SUCCEEDED, got %s", verifiedPayment.Status)
	}
}
