package vehicle

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"time"

	"gorm.io/gorm"
	"tj-vehicle-service/internal/models"
	"tj-vehicle-service/internal/repository"
	"tj-vehicle-service/internal/rabbitmq"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// Titik geofence
var geofenceLat float64 = -6.2088
var geofenceLng float64 = 106.8456
var geofenceRadius float64 = 50 // meter

func StartLocationSubscriber(client mqtt.Client, db *gorm.DB, vehicleID string) {
	topic := fmt.Sprintf("/fleet/vehicle/%s/location", vehicleID)
	repo := repository.NewVehicleRepository(db)

	client.Subscribe(topic, 0, func(client mqtt.Client, msg mqtt.Message) {
		fmt.Println("Subscribe MQTT:")
		var loc models.VehicleLocation
		if err := json.Unmarshal(msg.Payload(), &loc); err != nil {
			log.Println("Failed to unmarshal message:", err)
			return
		}

		if err := repo.SaveVehicleLocation(&loc); err != nil {
			log.Println("Failed to save location:", err)
			return
		}

		fmt.Println("Saved DB:", loc)

		// Cek geofence
		if distance(loc.Latitude, loc.Longitude, geofenceLat, geofenceLng) <= geofenceRadius {
			event := rabbitmq.GeofenceEvent{
				VehicleID: vehicleID,
				Event:     "geofence_entry",
				Location: rabbitmq.Location{
					Latitude:  loc.Latitude,
					Longitude: loc.Longitude,
				},
				Timestamp: time.Now().Unix(),
			}

			if err := rabbitmq.PublishGeofenceEvent(event); err != nil {
				log.Println("Failed to publish geofence event:", err)
				return
			}
			fmt.Println("Published event GEOFENCE: ", event)
		}
	})
}

func distance(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6371000 // radius bumi dalam meter

	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	deltaLat := (lat2 - lat1) * math.Pi / 180
	deltaLng := (lng2 - lng1) * math.Pi / 180

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*math.Sin(deltaLng/2)*math.Sin(deltaLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}