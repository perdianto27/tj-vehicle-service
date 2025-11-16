package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
    AppEnv  string `mapstructure:"APP_ENV"`
    AppPort string `mapstructure:"APP_PORT"`
    // PostgreSQL
    DBHost     string `mapstructure:"DB_HOST"`
    DBPort     string `mapstructure:"DB_PORT"`
    DBUser     string `mapstructure:"DB_USER"`
    DBPassword string `mapstructure:"DB_PASSWORD"`
    DBName     string `mapstructure:"DB_NAME"`
    DatabaseURL string
    // RabbitMQ
    RabbitUser string `mapstructure:"RABBITMQ_USER"`
    RabbitPass string `mapstructure:"RABBITMQ_PASS"`
    RabbitHost string `mapstructure:"RABBITMQ_HOST"`
    RabbitPort string `mapstructure:"RABBITMQ_PORT"`
		RabbitMQURL string
    // MQTT
    MQTTBroker   string `mapstructure:"MQTT_BROKER"`
    VehicleID     string `mapstructure:"VEHICLE_ID"`
}

func LoadConfig() *Config {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		panic(err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		panic(err)
	}

	// DatabaseURL otomatis
	cfg.DatabaseURL = fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	// RabbitMQURL otomatis
	cfg.RabbitMQURL = fmt.Sprintf(
		"amqp://%s:%s@%s:%s/",
		cfg.RabbitUser,
		cfg.RabbitPass,
		cfg.RabbitHost,
		cfg.RabbitPort,
	)

	return &cfg
}