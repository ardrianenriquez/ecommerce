package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/ardrianenriquez/ecommerce/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
)

func main() {
	cfg := config.Load()

	// Run migrations on start up
	if err := runMigrations(cfg); err != nil {
		log.Fatal("Migration failed: %v", err)
	}

	// Start the server\
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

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
	// dsn := fmt.Sprintf("posgres://%s:%s@%s:%d/%s?ssmode=disable",
	// 	cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	// return migrate.New(
	// 	"file://migrations",
	// 	&postgres.WithInstance(dsn, &postgres.Config{}),
	// ).Up()

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	m, err := migrate.New(
		"file://migrations",
		&postgres.WithInstance(dsn, *postgres.Config{}),
	)
}
