package services

import (
    "tj-vehicle-service/internal/vehicle"
    "github.com/eclipse/paho.mqtt.golang"
    "gorm.io/gorm"
)

func StartMQTT(client mqtt.Client, db *gorm.DB, vehicleID string) {
    go vehicle.StartLocationPublisher(client, vehicleID)
    go vehicle.StartLocationSubscriber(client, db, vehicleID)
}