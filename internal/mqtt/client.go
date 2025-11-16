package mqtt

import (
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"tj-vehicle-service/internal/config"
	"tj-vehicle-service/internal/logger"
)

func NewMQTTClient(cfg *config.Config, log logger.Logger, clientID string) mqtt.Client {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(cfg.MQTTBroker)
	opts.SetClientID(clientID)
	opts.SetAutoReconnect(true)

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatal().Err(token.Error()).Msg("MQTT connection failed")
	}

	log.Info().
    Msgf("Connected to MQTT broker %s", cfg.MQTTBroker)

	return client
}