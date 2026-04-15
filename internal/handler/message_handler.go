package handler

import (
	"encoding/json"
	"go-iot/main/internal/models"
	"go-iot/main/internal/worker"
	"strings"
	"time"
)

type MessageHandler struct {
	job MessageStoreI
}

type MessageStoreI interface {
	Submit(worker.Job)
}

func NewMessageHandler(w MessageStoreI) *MessageHandler {
	return &MessageHandler{
		job: w,
	}
}

type payload struct {
	Type      string `json:"type"`
	Value     string `json:"value"`
	Timestamp int64  `json:"timestamp"`
}

func extractDeviceID(topic string) string {
	parts := strings.Split(topic, "/")
	if len(parts) > 2 {
		return parts[1]
	}
	return "unknown"
}
func (h *MessageHandler) Handle(topic string, msg []byte) error {
	var p payload
	if err := json.Unmarshal(msg, &p); err != nil {
		return err
	}
	r := models.Reading{
		DeviceID:  extractDeviceID(topic),
		Type:      p.Type,
		Value:     p.Value,
		Timestamp: time.Unix(p.Timestamp, 0),
	}
	h.job.Submit(worker.Job{Reading: r})
	return nil
}
