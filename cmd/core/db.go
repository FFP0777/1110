package main

import (
	"context"
	"fmt"
	"log"
	"lightpay-backend/internal/domain/repositories/dbrepo"
	"lightpay-backend/internal/infra/database"

	_ "github.com/go-sql-driver/mysql"
)

func (app *application) connectToDB() error {
	// Load connection pool configuration from environment
	config := database.LoadPoolConfigFromEnv()

	// Create new connection pool
	pool, err := database.NewPool(app.DSN, config)
	if err != nil {
		return fmt.Errorf("failed to create database pool: %w", err)
	}

	app.Pool = pool
	app.Repo = dbrepo.NewMySQLRepo(pool.DB())

	log.Printf("✓ Database connection pool established successfully")
	log.Printf("✓ Repository initialized with shared connection pool")
	return nil
}

// shutdown handles graceful shutdown of all resources
func (app *application) shutdown() {
	log.Println("Shutting down application resources...")

	// Close database connection pool
	if app.Pool != nil {
		if err := app.Pool.Close(); err != nil {
			log.Printf("Error closing database pool: %v", err)
		}
	}

	log.Println("✓ All resources cleaned up successfully")
}

// healthCheck performs health checks on all services
func (app *application) healthCheck(ctx context.Context) map[string]string {
	status := make(map[string]string)

	// Database health check
	if app.Pool != nil {
		if err := app.Pool.HealthCheck(ctx); err != nil {
			status["database"] = fmt.Sprintf("unhealthy: %v", err)
		} else {
			status["database"] = "healthy"
		}
	} else {
		status["database"] = "not initialized"
	}

	// Repository health check
	if app.Repo != nil {
		// Test database connection
		if err := app.Repo.HealthCheck(ctx); err != nil {
			status["repository"] = fmt.Sprintf("unhealthy: %v", err)
		} else {
			status["repository"] = "healthy"
		}
	} else {
		status["repository"] = "not initialized"
	}

	status["application"] = "healthy"
	return status
}
