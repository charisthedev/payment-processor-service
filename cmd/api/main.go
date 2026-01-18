package main

import (
	"log"

	"github.com/charis/go-payment-processor/internal/adapters/handlers/http"
	"github.com/charis/go-payment-processor/internal/adapters/processors"
	"github.com/charis/go-payment-processor/internal/adapters/repositories"
	"github.com/charis/go-payment-processor/internal/core/services"
	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Initialize Adapters (Infrastructure)
	repo := repositories.NewMemRepository()
	processor := processors.NewDummyProcessor()

	// 2. Initialize Service (Application)
	svc := services.NewPaymentService(repo, processor)

	// 3. Initialize Handler (Interface Adapter)
	handler := http.NewHandler(svc)

	// 4. Setup Router
	r := gin.Default()
	http.RegisterRoutes(r, handler)

	// 5. Start Server
	log.Println("Starting server on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
