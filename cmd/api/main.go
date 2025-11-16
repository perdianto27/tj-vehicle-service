package main

import (
	"fmt"
	"time"

	"tj-vehicle-service/internal/api"
	"tj-vehicle-service/internal/config"
	"tj-vehicle-service/internal/db"
	"tj-vehicle-service/internal/logger"
	"tj-vehicle-service/internal/mqtt"
	"tj-vehicle-service/internal/services"
	"tj-vehicle-service/internal/app"
	"tj-vehicle-service/internal/rabbitmq"
)

func main() {
	// Load ENV
	cfg := config.LoadConfig()

	// Init Logger
	log := logger.NewLogger(cfg.AppEnv)

	// Init DB connection
	dbConn, err := db.NewPostgresDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to DB")
	}

	// Setup MQTT client
	clientID := fmt.Sprintf("vehicle-%s-%s", cfg.VehicleID, time.Now().Format("150405"))
	client := mqtt.NewMQTTClient(cfg, log, clientID)

	// Connect MQTT FIRST before services/subscribers
	token := client.Connect()
	if !token.WaitTimeout(5 * time.Second) {
			log.Fatal().Msg("MQTT connect timeout")
	}
	if token.Error() != nil {
			log.Fatal().Err(token.Error()).Msg("Failed to connect to MQTT broker")
	}

	services.StartMQTT(client, dbConn, cfg.VehicleID)

	go rabbitmq.StartGeofenceWorker()

	container := app.NewContainer(dbConn)

	server := api.NewServer(cfg, log, container)

	log.Info().Msg("Starting Fiber API Server...")

	// FIX: gunakan 'server' bukan variabel lain
	if err := server.Listen(":" + cfg.AppPort); err != nil {
		log.Fatal().Err(err).Msg("Fiber failed to start")
	}
}