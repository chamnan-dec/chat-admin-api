package main

import (
	"context"
	"fmt"
	"github.com/chamnan-dec/chat-admin-api/internal/db"
	"github.com/chamnan-dec/chat-admin-api/internal/httpserver"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}

	// Init DB
	pool, err := db.NewPool(dsn)
	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}
	defer pool.Close()

	// Init router
	router := httpserver.NewRouter(pool)
	router.Use(gin.Logger(), gin.Recovery())

	srv := &http.Server{
		Addr:    fmt.Sprintf("%v:%v", os.Getenv("SERVER_API_HOST"), os.Getenv("SERVER_API_PORT")),
		Handler: router,
	}

	// Start server in goroutine
	go func() {
		log.Println("Starting server at :" + os.Getenv("SERVER_API_PORT"))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s", err)
		}
	}()

	// ---- Graceful Shutdown -----
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	pool.Close()

	log.Println("Server exiting")
}
