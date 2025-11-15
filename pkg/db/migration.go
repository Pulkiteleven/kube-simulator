package db

import (
	"kwok-simulator/pkg/logger"

	"go.uber.org/zap"
)

// DBMigration runs database migrations
func DBMigration() {
	logger.Info("Starting database migration")

	// Auto migrate all models
	err := DBConnPool.AutoMigrate(
		&NodePool{},
		&Node{},
		&Pod{},
		&Deployment{},
		&DownscalingEvent{},
		&Simulation{},
		&SimulationStart{},
		&CompletedSimulation{},
		&SimulationExecution{},
	)

	if err != nil {
		logger.Fatal("Failed to migrate database", zap.Error(err))
	}

	logger.Info("Database migration completed successfully")
}
