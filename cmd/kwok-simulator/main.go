package main

import (
	"os"

	initializer "kwok-simulator/init"
	"kwok-simulator/pkg/db"
	"kwok-simulator/routes"

	"kwok-simulator/pkg/logger"

	"github.com/spf13/viper"
	"go.uber.org/zap"
)

func main() {
	{ // Load Configs and Environment Variables
		_, err := initializer.LoadConfig(".")
		if err != nil {
			logger.Fatal("Failed to load application config", zap.Error(err))
		}

		// Set profile based on environment
		profile := os.Getenv("PROFILE")
		if profile == "" {
			profile = "development"
		}
		viper.Set("profile", profile)
	}

	{ // Initialize Connection to DB
		db.DBMigration() // Connect to KWOK Simulator DB
		defer db.DBClose()
	}

	{ // TODO: Initialize Telemetry (logs and metrics)
		// Add metrics initialization here if needed
	}

	// Initialize router
	router := routes.NewRouter()

	// Start web server
	logger.Info("Starting KWOK Simulator web server")
	err := router.Run(":" + viper.GetString("SERVER_PORT"))
	if err != nil {
		logger.Fatal("Failed to start web server", zap.Error(err))
	}
}
