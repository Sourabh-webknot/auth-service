package app

import (
	"auth-service/config"
	"auth-service/internal/handler"
	"auth-service/internal/repository"
	"auth-service/internal/routes"
	"auth-service/internal/usecase"
	"auth-service/pkg/database"
	"auth-service/pkg/logger"
	"auth-service/pkg/redis"
	"auth-service/pkg/token"
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
)

func Run(ctx context.Context) {
	// Initialize logger
	logger.Init(config.Cfg.Log.Level)

	// Initialize database
	db, err := database.New(ctx)
	if err != nil {
		logger.L.Fatal("database connection error: %v", err)
	}
	defer db.Close()

	// Initialize cache
	cache, err := redis.New(ctx)
	if err != nil {
		logger.L.Fatal("redis connection error: %v", err)
	}
	defer cache.Close()

	// Initialize router
	router := chi.NewRouter()

	// Initialize dependencies
	userRepo := repository.NewUserRepository(db)
	tokenProvider := token.NewProvider(token.Config{
		AccessSecret:  config.Cfg.JWT.AccessSecret,
		RefreshSecret: config.Cfg.JWT.RefreshSecret,
		AccessTTL:     config.Cfg.JWT.AccessTTL,
		RefreshTTL:    config.Cfg.JWT.RefreshTTL,
	})
	authUsecase := usecase.NewAuthUsecase(userRepo, tokenProvider)
	handlers := handler.Handlers{
		AuthHandler:   handler.NewAuthHandler(authUsecase),
		HealthHandler: handler.NewHealthHandler(),
	}

	// Register routes
	routes.RegisterRoutes(router, handlers)

	// Start server
	addr := config.Cfg.Host + ":" + config.Cfg.Port
	if addr == ":" {
		addr = ":8081"
	}

	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	serverCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		logger.L.Info("Shutdown signal received, draining connections...")
		cancel()
	}()

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.L.Fatal("server error: %v", err)
		}
	}()

	// Wait for shutdown signal
	logger.L.Info("Server is running on %s", addr)
	<-serverCtx.Done()

	// Shutdown server
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.L.Error("Shutdown error: %v", err)
	}
	logger.L.Info("Server stopped")
}
