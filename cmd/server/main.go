package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/KozhInna/playground-finder/internal/config"
	"github.com/KozhInna/playground-finder/internal/db"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env into the environment (ignored if the file is missing)
	godotenv.Load()

	// Read and validate PORT and DATABASE_URL
	cfg, err := config.Load()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	ctx := context.Background()

	// Open the connection pool and ping it
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer pool.Close()

	// Router with the default logger and panic recovery middleware
	r := gin.Default()

	// DB health check on each request
	r.GET("/health", func(c *gin.Context) {
		pingCtx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
		defer cancel()

		if err := pool.Ping(pingCtx); err != nil {
			c.Error(err)
			c.JSON(http.StatusServiceUnavailable, gin.H{"db": "down"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"db": "ok"})
	})

	// Start the server (blocks until it stops)
	if err := r.Run(":" + cfg.Port); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
