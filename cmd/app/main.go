package main

import (
	"log"

	"go-onion-boilerplate/config"
	_ "go-onion-boilerplate/docs" // Import docs for Swagger
	"go-onion-boilerplate/internal/app"
)

func main() {
	// Configuration.
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}

	// Run.
	app.Run(cfg)
}
