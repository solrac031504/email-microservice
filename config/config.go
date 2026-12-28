// Package config provides a clean structure for application configurations.
package config

import (
	"log/slog"
	"sync"

	"github.com/spf13/viper"
)

// Database holds the configuration for connecting to the application database.
type Database struct {
	Host     string
	Port     int
	Name     string
	User     string
	Password string
	SslMode  string
}

// Rabbit holds the configuration for the RabbitMQ message broker.
type Rabbit struct {
	Host        string
	Port        int
	User        string
	Password    string
	QueueName   string
	ConsumePool string
}

// Mailgun holds the configuration for sending emails via the Mailgun API.
type Mailgun struct {
	ApiKey string
	Domain string
}

// Grpc holds the configuration for gRPC.
type Grpc struct {
	Port int
}

// Gateway holds the configuration for gRPC gateway.
type Gateway struct {
	Port int
}

// Config bundles all of the individual configurable tools and applications.
type Config struct {
	Database Database
	Rabbit   Rabbit
	Mailgun  Mailgun
	Grpc     Grpc
	Gateway  Gateway
}

// config is the loaded application configuration referenced in the application.
var config *Config

// LoadConfigFromEnv loads the application configuration from a configuration file.
func LoadConfigFromEnv() *Config {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()
	viper.AddConfigPath("..")

	// Run only once
	var once sync.Once

	if err := viper.ReadInConfig(); err != nil {
		slog.Error("Failed to load config", "err", err.Error())
	}

	once.Do(func() {
		if err := viper.Unmarshal(&config); err != nil {
			slog.Error("Failed to unmarshal config", "err", err.Error())
		}
	})

	return config
}
