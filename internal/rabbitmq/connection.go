package rabbitmq

import (
	"log"

	"tj-vehicle-service/internal/config"

	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	conn *amqp.Connection
	cfg  *config.Config
)

// Init membaca config dan membuat connection
func Init() {
	if cfg == nil {
		cfg = config.LoadConfig()
	}

	if conn != nil {
		return
	}

	var err error
	conn, err = amqp.Dial(cfg.RabbitMQURL)
	if err != nil {
		log.Fatal("Failed to connect to RabbitMQ:", err)
	}

	log.Println("Connected to RabbitMQ")
}

// GetConnection mengembalikan singleton connection
func GetConnection() *amqp.Connection {
	if conn == nil {
		Init()
	}
	return conn
}