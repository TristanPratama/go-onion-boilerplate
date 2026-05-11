package app

import (
	"fmt"
	"go-onion-boilerplate/config"
	"go-onion-boilerplate/internal/container"
	"go-onion-boilerplate/internal/routes"
	"go-onion-boilerplate/pkg/httpserver"
	"os"
	"os/signal"
	"syscall"
)

// Run creates objects via constructors.
func Run(cfg *config.Config) {
	// Initialized container
	container, err := container.New(cfg)
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize container: %v", err))
	}
	defer func() {
		if closeErr := container.Infra.Close(); closeErr != nil {
			container.Infra.Logger.Error(fmt.Errorf("app - Run - infra.Close: %w", closeErr))
		}
	}()

	container.Infra.Logger.Info("app - Run - container initialized")

	// Setup routes
	router := routes.SetupRoutes(container)

	// Setup HTTP server
	httpServer := httpserver.New(router, httpserver.Port(cfg.HTTP.Port))
	container.Infra.Logger.Info(fmt.Sprintf("app - Run - HTTP server starting on port %s", cfg.HTTP.Port))

	// Waiting signal
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	select {
	case s := <-interrupt:
		container.Infra.Logger.Info("app - Run - signal: " + s.String())
	case err = <-httpServer.Notify():
		container.Infra.Logger.Error(fmt.Errorf("app - Run - httpServer.Notify: %w", err))
	}

	// Shutdown.
	err = httpServer.Shutdown()
	if err != nil {
		container.Infra.Logger.Error(fmt.Errorf("app - Run - httpServer.Shutdown: %w", err))
	}

}
