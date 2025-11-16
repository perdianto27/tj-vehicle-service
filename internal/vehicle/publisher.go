package vehicle

import (
	"encoding/json"
	"fmt"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type VehicleLocation struct {
	VehicleID string  `json:"vehicle_id"`
	Lat       float64 `json:"lat"`
	Lng       float64 `json:"lng"`
	Timestamp int64   `json:"timestamp"`
}

func StartLocationPublisher(client mqtt.Client, vehicleID string) {
	topic := fmt.Sprintf("/fleet/vehicle/%s/location", vehicleID)

	// Daftar lokasi hardcode: sebagian masuk geofence, sebagian keluar
	locations := []struct{ Lat, Lng float64 }{
		{-6.2088, 106.8456}, // masuk
		{-6.2089, 106.8457}, // masuk
		{-6.2095, 106.8465}, // keluar
		{-6.2100, 106.8440}, // keluar
		{-6.2087, 106.8455}, // masuk
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	i := 0
	for {
		<-ticker.C

		// ambil lokasi secara bergantian
		loc := locations[i%len(locations)]
		i++

		data := VehicleLocation{
			VehicleID: vehicleID,
			Lat:       loc.Lat,
			Lng:       loc.Lng,
			Timestamp: time.Now().Unix(),
		}

		payload, _ := json.Marshal(data)
		token := client.Publish(topic, 0, false, payload)
		token.Wait()

		fmt.Println("Published MQTT: ", string(payload))
	}
}