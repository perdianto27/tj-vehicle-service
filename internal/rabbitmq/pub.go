package rabbitmq

import (
	"encoding/json"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Location struct {
    Latitude  float64 `json:"latitude"`
    Longitude float64 `json:"longitude"`
}

type GeofenceEvent struct {
    VehicleID string   `json:"vehicle_id"`
    Event     string   `json:"event"`
    Location  Location `json:"location"`
    Timestamp int64    `json:"timestamp"`
}

func PublishGeofenceEvent(event GeofenceEvent) error {
	conn := GetConnection()
	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	exchange := "fleet.events"
	if err := ch.ExchangeDeclare(exchange, "fanout", true, false, false, false, nil); err != nil {
		return err
	}

	body, err := json.Marshal(event)
	if err != nil {
		return err
	}
	log.Println("PublishGeofenceEvent:", string(body))
	return ch.Publish(exchange, "", false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        body,
	})
}