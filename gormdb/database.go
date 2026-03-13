package gormdb

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/cirius-go/common/logger/loggorm"
	"gorm.io/gorm"
)

// Config represents the configuration for the database connection.
type Config struct {
	Logging   loggorm.Config `envPrefix:"LOGGING_"`
	Dialector gorm.Dialector `env:"-"`
}

// New creates new database connection to the database server with default
// configuration.
func New(cfg Config) (*gorm.DB, *sql.DB, error) {
	dialector := cfg.Dialector
	if dialector == nil {
		return nil, nil, fmt.Errorf("dialector cannot be nil")
	}

	lg := loggorm.New(loggorm.Config{
		Silent:               cfg.Logging.Silent,
		Logger:               cfg.Logging.Logger,
		SlowThreshold:        cfg.Logging.SlowThreshold,
		ParameterizedQueries: cfg.Logging.ParameterizedQueries,
	})
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger:                                   lg,
		AllowGlobalUpdate:                        false,
		CreateBatchSize:                          1000,
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("cannot establish connection: %w", err)
	}
	sqldb, err := db.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("cannot get generic db instance: %w", err)
	}
	sqldb.SetMaxIdleConns(10)
	sqldb.SetMaxOpenConns(10)
	sqldb.SetConnMaxLifetime(10 * time.Minute)
	sqldb.SetConnMaxIdleTime(10 * time.Minute)
	return db, sqldb, nil
}
