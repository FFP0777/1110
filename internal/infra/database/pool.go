package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// PoolConfig holds database connection pool configuration
type PoolConfig struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	MonitorInterval time.Duration
}

// DefaultPoolConfig returns sensible default configuration
func DefaultPoolConfig() PoolConfig {
	return PoolConfig{
		MaxOpenConns:    25,
		MaxIdleConns:    25,
		ConnMaxLifetime: 5 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
		MonitorInterval: 30 * time.Second,
	}
}

// LoadPoolConfigFromEnv loads configuration from environment variables
func LoadPoolConfigFromEnv() PoolConfig {
	config := DefaultPoolConfig()

	if val := getEnvAsInt("DB_MAX_OPEN_CONNS", config.MaxOpenConns); val > 0 {
		config.MaxOpenConns = val
	}

	if val := getEnvAsInt("DB_MAX_IDLE_CONNS", config.MaxIdleConns); val > 0 {
		config.MaxIdleConns = val
	}

	if val := getEnvAsInt("DB_CONN_MAX_LIFETIME", int(config.ConnMaxLifetime.Seconds())); val > 0 {
		config.ConnMaxLifetime = time.Duration(val) * time.Second
	}

	if val := getEnvAsInt("DB_CONN_MAX_IDLE_TIME", int(config.ConnMaxIdleTime.Seconds())); val > 0 {
		config.ConnMaxIdleTime = time.Duration(val) * time.Second
	}

	if val := getEnvAsInt("DB_POOL_MONITOR_INTERVAL", int(config.MonitorInterval.Seconds())); val > 0 {
		config.MonitorInterval = time.Duration(val) * time.Second
	}

	return config
}

func getEnvAsInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if intVal, err := strconv.Atoi(val); err == nil {
			return intVal
		}
	}
	return defaultVal
}

// Pool manages database connection pool with monitoring
type Pool struct {
	db       *sql.DB
	config   PoolConfig
	stopChan chan struct{}
	wg       sync.WaitGroup
	once     sync.Once
}

// NewPool creates a new database connection pool
func NewPool(dsn string, config PoolConfig) (*Pool, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(config.MaxOpenConns)
	db.SetMaxIdleConns(config.MaxIdleConns)
	db.SetConnMaxLifetime(config.ConnMaxLifetime)
	db.SetConnMaxIdleTime(config.ConnMaxIdleTime)

	// Test the connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	pool := &Pool{
		db:       db,
		config:   config,
		stopChan: make(chan struct{}),
	}

	// Start monitoring
	pool.startMonitoring()

	log.Printf("Database connection pool created successfully")
	log.Printf("  - Max Open Connections: %d", config.MaxOpenConns)
	log.Printf("  - Max Idle Connections: %d", config.MaxIdleConns)
	log.Printf("  - Connection Max Lifetime: %v", config.ConnMaxLifetime)
	log.Printf("  - Connection Max Idle Time: %v", config.ConnMaxIdleTime)

	return pool, nil
}

// DB returns the underlying sql.DB instance
func (p *Pool) DB() *sql.DB {
	return p.db
}

// Stats returns current connection pool statistics
func (p *Pool) Stats() sql.DBStats {
	return p.db.Stats()
}

// HealthCheck performs a health check on the database connection
func (p *Pool) HealthCheck(ctx context.Context) error {
	if err := p.db.PingContext(ctx); err != nil {
		return fmt.Errorf("database health check failed: %w", err)
	}
	return nil
}

// startMonitoring starts the connection pool monitoring goroutine
func (p *Pool) startMonitoring() {
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		ticker := time.NewTicker(p.config.MonitorInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				p.logStats()
			case <-p.stopChan:
				return
			}
		}
	}()
}

// logStats logs current connection pool statistics
func (p *Pool) logStats() {
	stats := p.db.Stats()

	log.Printf("DB Pool Stats - Open: %d, InUse: %d, Idle: %d, WaitCount: %d, WaitDuration: %v",
		stats.OpenConnections,
		stats.InUse,
		stats.Idle,
		stats.WaitCount,
		stats.WaitDuration,
	)

	// Check for potential issues
	if stats.WaitCount > 0 {
		log.Printf("WARNING: Database connection pool under stress - %d queries waiting for %v",
			stats.WaitCount, stats.WaitDuration)
	}

	utilizationRate := float64(stats.InUse) / float64(p.config.MaxOpenConns)
	if utilizationRate > 0.8 {
		log.Printf("WARNING: High connection utilization - %.1f%% (%d/%d connections in use)",
			utilizationRate*100, stats.InUse, p.config.MaxOpenConns)
	}

	if stats.MaxOpenConnections > 0 && stats.OpenConnections == stats.MaxOpenConnections {
		log.Printf("INFO: Connection pool at maximum capacity - %d connections", stats.OpenConnections)
	}
}

// Close gracefully closes the connection pool
func (p *Pool) Close() error {
	var err error
	p.once.Do(func() {
		log.Println("Closing database connection pool...")

		// Stop monitoring
		close(p.stopChan)

		// Wait for monitoring goroutine to finish
		done := make(chan struct{})
		go func() {
			p.wg.Wait()
			close(done)
		}()

		// Wait for graceful shutdown or timeout
		select {
		case <-done:
			log.Println("Connection pool monitoring stopped")
		case <-time.After(5 * time.Second):
			log.Println("Warning: Connection pool monitoring shutdown timed out")
		}

		// Close the database
		if closeErr := p.db.Close(); closeErr != nil {
			log.Printf("Error closing database: %v", closeErr)
			err = closeErr
		} else {
			log.Println("Database connection pool closed successfully")
		}
	})

	return err
}
