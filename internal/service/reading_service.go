package service

import (
	"errors"
	"go-iot/main/internal/models"
	"time"
)

type ReadingService struct {
	store ReadingI
}

type ReadingI interface {
	Save(models.Reading)
	All() []models.Reading
}

func NewReadingService(s ReadingI) *ReadingService {
	return &ReadingService{
		store: s,
	}
}
func (s *ReadingService) Process(r models.Reading) error {
	if r.DeviceID == "" {
		return errors.New("missing device_id")
	}

	if r.Type == "" {
		return errors.New("missing type")
	}

	if r.Timestamp.IsZero() {
		r.Timestamp = time.Now()
	}

	s.store.Save(r)
	return nil
}
