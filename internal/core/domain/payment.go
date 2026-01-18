package domain

import (
	"time"

	"github.com/google/uuid"
)

type PaymentStatus string

const (
	PaymentStatusPending    PaymentStatus = "PENDING"
	PaymentStatusProcessing PaymentStatus = "PROCESSING"
	PaymentStatusSucceeded  PaymentStatus = "SUCCEEDED"
	PaymentStatusFailed     PaymentStatus = "FAILED"
)

type Payment struct {
	ID        string
	Amount    float64
	Currency  string
	Status    PaymentStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewPayment(amount float64, currency string) *Payment {
	return &Payment{
		ID:        uuid.New().String(),
		Amount:    amount,
		Currency:  currency,
		Status:    PaymentStatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func (p *Payment) Processing() {
	p.Status = PaymentStatusProcessing
	p.UpdatedAt = time.Now()
}

func (p *Payment) Succeed() {
	p.Status = PaymentStatusSucceeded
	p.UpdatedAt = time.Now()
}

func (p *Payment) Fail() {
	p.Status = PaymentStatusFailed
	p.UpdatedAt = time.Now()
}
