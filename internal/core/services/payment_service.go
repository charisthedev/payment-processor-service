package services

import (
	"context"
	"github.com/charis/go-payment-processor/internal/core/domain"
	"github.com/charis/go-payment-processor/internal/core/ports"
)

type PaymentService struct {
	repo      ports.PaymentRepository
	processor ports.PaymentProcessor
}

func NewPaymentService(repo ports.PaymentRepository, processor ports.PaymentProcessor) *PaymentService {
	return &PaymentService{
		repo:      repo,
		processor: processor,
	}
}

func (s *PaymentService) InitializePayment(ctx context.Context, amount float64, currency string) (*domain.Payment, error) {
	if amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}

	payment := domain.NewPayment(amount, currency)

	if err := s.processor.Initialize(ctx, payment); err != nil {
		return nil, err
	}

	if err := s.repo.Save(ctx, payment); err != nil {
		return nil, err
	}

	return payment, nil
}

func (s *PaymentService) VerifyPayment(ctx context.Context, id string) (*domain.Payment, error) {
	payment, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := s.processor.Verify(ctx, payment); err != nil {
		// Even if verify fails, we might want to return the payment state as is, or handle it.
		// For this simplified version, we return the error.
		return nil, err
	}
	
	// Re-save the payment to persist any status changes made by the processor
	if err := s.repo.Save(ctx, payment); err != nil {
		return nil, err
	}

	return payment, nil
}
