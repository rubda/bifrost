package configstore

import (
	"context"
	"fmt"

	spanner "github.com/googleapis/go-gorm-spanner"
	"github.com/maximhq/bifrost/core/schemas"
	"gorm.io/gorm"
)

// SpannerConfig represents the configuration for a Spanner database.
type SpannerConfig struct {
	ProjectID    string `json:"project_id"`
	InstanceID   string `json:"instance_id"`
	DatabaseName string `json:"database_name"`
}

// newSpannerConfigStore creates a new Spanner config store.
func newSpannerConfigStore(ctx context.Context, config *SpannerConfig, logger schemas.Logger) (ConfigStore, error) {
	// Build the Spanner connection string
	// Format: projects/{project}/instances/{instance}/databases/{database}
	dsn := fmt.Sprintf("projects/%s/instances/%s/databases/%s",
		config.ProjectID, config.InstanceID, config.DatabaseName)

	db, err := gorm.Open(spanner.New(spanner.Config{
		DriverName: "spanner",
		DSN:        dsn,
	}), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Spanner: %w", err)
	}

	d := &RDBConfigStore{db: db, logger: logger}

	// Run migrations
	if err := triggerMigrations(ctx, db); err != nil {
		// Closing the DB connection
		if sqlDB, dbErr := db.DB(); dbErr == nil {
			if closeErr := sqlDB.Close(); closeErr != nil {
				logger.Error("failed to close DB connection: %v", closeErr)
			}
		}
		return nil, err
	}

	return d, nil
}
