// Package smarthome holds the application logic: what users can do with their
// home. It does not depend on how it is called, so the command line and the MCP
// server share it, and an HTTP API could too.
package smarthome

import (
	"context"
	"time"

	"github.com/kaweue/shc-mcp/internal/shc"
)

// Controller is what the service needs from a smart home controller. *shc.Client implements it.
type Controller interface {
	Devices(ctx context.Context) ([]shc.Device, error)
	Rooms(ctx context.Context) ([]shc.Room, error)
	PowerSwitch(ctx context.Context, deviceID string) (shc.SwitchState, error)
	SetPowerSwitch(ctx context.Context, deviceID string, state shc.SwitchState) error
}

// Service provides the smart home operations.
type Service struct {
	controller Controller

	// How long to wait for a device to switch, and how often to check.
	confirmTimeout  time.Duration
	confirmInterval time.Duration
}

// NewService returns a service that uses the given controller.
func NewService(controller Controller) *Service {
	return &Service{
		controller:      controller,
		confirmTimeout:  5 * time.Second,
		confirmInterval: 300 * time.Millisecond,
	}
}

func (s *Service) roomNames(ctx context.Context) (map[string]string, error) {
	rooms, err := s.controller.Rooms(ctx)
	if err != nil {
		return nil, err
	}
	names := make(map[string]string, len(rooms))
	for _, room := range rooms {
		names[room.ID] = room.Name
	}
	return names, nil
}
