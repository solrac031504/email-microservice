package database

import (
	"fmt"
	"log/slog"

	"github.com/solrac031504/email-microservice/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// NewDatabase establishes a connection to the Postgres database defined in Config.
func NewDatabase(config *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		config.Database.Host,
		config.Database.User,
		config.Database.Password,
		config.Database.Name,
		config.Database.Port,
		config.Database.SslMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		slog.Error("Failed to open connection to the database", "err", err.Error())

		return nil, err
	}

	return db, nil
}
