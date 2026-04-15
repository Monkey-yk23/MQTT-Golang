package models

import "time"

type Reading struct {
	DeviceID  string    `json:"device_id"`
	Type      string    `json:"type"`
	Value     string    `json:"value"`
	Timestamp time.Time `json:"timestamp"`
}
