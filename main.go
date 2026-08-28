package main

import (
	"log"
	"petunia/internal/config"
	"petunia/internal/router"
)

func main() {
	cfg, err := config.LoadAppConfig()
	if err != nil {
		log.Fatalf("invalid application configuration: %v", err)
	}
	config.InitDB(cfg.Database)
	config.InitRedis()
	r := router.Setup()

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
