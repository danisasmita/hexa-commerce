package main

import (
	"backend/internal/adapters/inbound/http"
	"backend/internal/adapters/outbound/postgres"
	"backend/internal/core/services"
	"backend/pkg/database"
	"backend/pkg/security"
	"backend/pkg/telemetry"
	"context"
	"log"
)

// @title Hexa Commerce API
// @version 1.0
// @description This is a sample e-commerce server.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1
func main() {
	ctx := context.Background()

	// 0. Observability (OpenTelemetry + Jaeger)
	tp, err := telemetry.InitTracer("hexa-commerce-api")
	if err != nil {
		log.Printf("Failed to initialize OpenTelemetry tracer: %v", err)
	} else {
		defer func() {
			if err := tp.Shutdown(ctx); err != nil {
				log.Printf("Error shutting down tracer provider: %v", err)
			}
		}()
		log.Println("✅ OpenTelemetry Tracer connected to Jaeger")
	}

	// 1. Database Connection
	db, err := database.NewPostgresDB("localhost", "postgres", "password", "hexa_ecommerce", "5432")
	if err != nil {
		log.Fatalf("could not initialize database: %v", err)
	}

	// 2. Dependency Injection
	userRepo := postgres.NewUserRepository(db)
	hasher := security.NewPasswordHasher()
	tokenManager := security.NewTokenManager()
	userService := services.NewUserService(userRepo, hasher, tokenManager)
	
	// 3. Router & Server
	r := http.NewRouter(userService)
	
	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("could not run server: %v", err)
	}
}
