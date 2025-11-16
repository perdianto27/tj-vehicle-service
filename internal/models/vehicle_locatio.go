package models

type VehicleLocation struct {
	VehicleID string    `gorm:"not null" json:"vehicle_id"`
	Latitude  float64   `gorm:"not null" json:"lat"`
	Longitude float64   `gorm:"not null" json:"lng"`
	Timestamp int64     `gorm:"not null" json:"timestamp"`
}