// Package config provides a clean structure for application configurations.
package config

import (
	"bytes"
	"log/slog"
	"os"
	"sync"

	"github.com/spf13/viper"
)

// Database holds the configuration for connecting to the application database.
type Database struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Name     string `mapstructure:"name"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	SslMode  string `mapstructure:"ssl_mode"`
}

// Rabbit holds the configuration for the RabbitMQ message broker.
type Rabbit struct {
	Host        string `mapstructure:"host"`
	Port        int    `mapstructure:"port"`
	User        string `mapstructure:"user"`
	Password    string `mapstructure:"password"`
	QueueName   string `mapstructure:"queue_name"`
	ConsumePool int    `mapstructure:"consume_pool"`
}

// Mailgun holds the configuration for sending emails via the Mailgun API.
type Mailgun struct {
	ApiKey string `mapstructure:"api_key"`
	Domain string `mapstructure:"domain"`
}

// Grpc holds the configuration for gRPC.
type Grpc struct {
	Port int `mapstructure:"port"`
}

// Gateway holds the configuration for gRPC gateway.
type Gateway struct {
	Port int `mapstructure:"port"`
}

// Config bundles all of the individual configurable tools and applications.
type Config struct {
	Database Database `mapstructure:"domain"`
	Rabbit   Rabbit   `mapstructure:"rabbit"`
	Mailgun  Mailgun  `mapstructure:"mailgun"`
	Grpc     Grpc     `mapstructure:"grpc"`
	Gateway  Gateway  `mapstructure:"gateway"`
}

// config is the loaded application configuration referenced in the application.
var config *Config

// handleError logs an error to stderr with slog and exits with a fail code.
func handleError(message string, err string) {
	slog.Error(message, "err", err)
	os.Exit(1)
}

// LoadConfigFromEnv loads the application configuration from a configuration file.
func LoadConfigFromEnv() *Config {
	viper := viper.New()
	configEnv := os.Getenv("CONFIG")

	var once sync.Once

	if configEnv == "" {
		handleError("Provide config env variable", "CONFIG env variable was not provided")
	}

	viper.AutomaticEnv()
	viper.SetConfigType("toml")

	if err := viper.ReadConfig(bytes.NewReader([]byte(configEnv))); err != nil {
		handleError("Error reading config", err.Error())
	}

	once.Do(func() {
		if err := viper.Unmarshal(&config); err != nil {
			handleError("Cannot unmarshal CONFIG variable toml", err.Error())
		}
	})

	return config
}
