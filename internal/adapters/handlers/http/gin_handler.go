package http

import (
	"net/http"

	"github.com/charis/go-payment-processor/internal/core/services"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc *services.PaymentService
}

func NewHandler(svc *services.PaymentService) *Handler {
	return &Handler{svc: svc}
}

type createPaymentRequest struct {
	Amount   float64 `json:"amount" binding:"required"`
	Currency string  `json:"currency" binding:"required"`
}

func (h *Handler) CreatePayment(c *gin.Context) {
	var req createPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	payment, err := h.svc.InitializePayment(c.Request.Context(), req.Amount, req.Currency)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, payment)
}

func (h *Handler) GetPayment(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}
	
	// We use VerifyPayment to get the latest status
	payment, err := h.svc.VerifyPayment(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, payment)
}

func RegisterRoutes(r *gin.Engine, h *Handler) {
	r.POST("/payments", h.CreatePayment)
	r.GET("/payments/:id", h.GetPayment)
}
