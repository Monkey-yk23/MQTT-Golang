package store

import (
	"go-iot/main/internal/models"
	"log"
	"sync"
)

type Memory struct {
	mu       sync.RWMutex
	readings []models.Reading
}

func NewMemory() *Memory {
	return &Memory{
		readings: make([]models.Reading, 0),
	}
}
func (s *Memory) Save(r models.Reading) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.readings = append(s.readings, r)
	log.Printf("New Data Acquired %v", s.readings)
}
func (s *Memory) All() []models.Reading {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]models.Reading{}, s.readings...)
}
