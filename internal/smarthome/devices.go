package smarthome

import (
	"context"
	"fmt"
)

// Device is any device known to the controller.
type Device struct {
	ID     string
	Name   string
	Model  string
	Room   string
	Status string
}

// Devices lists all devices.
func (s *Service) Devices(ctx context.Context) ([]Device, error) {
	found, err := s.controller.Devices(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing devices: %w", err)
	}
	rooms, err := s.roomNames(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing rooms: %w", err)
	}
	devices := make([]Device, 0, len(found))
	for _, d := range found {
		devices = append(devices, Device{ID: d.ID, Name: d.Name, Model: d.Model, Room: rooms[d.RoomID], Status: d.Status})
	}
	return devices, nil
}
