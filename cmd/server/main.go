package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/ardrianenriquez/ecommerce/internal/config"
	"github.com/ardrianenriquez/ecommerce/internal/handlers"
	"github.com/gin-gonic/gin"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file" // <- needed for file://
	_ "github.com/lib/pq"                                // <- Postgres driver
)

func main() {
	cfg := config.Load()

	// Run migrations on start up
	if err := runMigrations(cfg); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	// Start the server\
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	authHandler := handlers.AuthHandler{DB: db}
	{
		v1 := r.Group("/v1")
		v1.POST("/auth/signup", handlers.AuthHandler())
	}

	r.GET("/users/:id", func(c *gin.Context) {
		id := c.Param("id")

		c.JSON(http.StatusOK, gin.H{
			"message": id,
		})
	})

	if err := r.Run(fmt.Sprintf(":%d", cfg.AppPort)); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}

func runMigrations(cfg *config.Config) error {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %v", err)
	}

	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping DB: %w", err)
	}

	defer db.Close()

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("failed to create postgres driver: %v", err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://migrations",
		"postgres",
		driver,
	)

	if err != nil {
		return fmt.Errorf("failed to create migrator: %v", err)
	}

	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migration: %v", err)
	}

	return nil
}
