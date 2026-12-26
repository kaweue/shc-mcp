package shc

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// ServicePowerSwitch is the service of devices that can be switched on and off.
const ServicePowerSwitch = "PowerSwitch"

// Device is a device paired with the controller.
type Device struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Model      string   `json:"deviceModel"`
	RoomID     string   `json:"roomId"`
	Status     string   `json:"status"`
	ServiceIDs []string `json:"deviceServiceIds"`
}

// Room is a room that devices can be assigned to.
type Room struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// SwitchState is the state of a power switch.
type SwitchState string

// Power switch states.
const (
	On  SwitchState = "ON"
	Off SwitchState = "OFF"
)

type powerSwitchState struct {
	Type        string      `json:"@type"`
	SwitchState SwitchState `json:"switchState"`
}

// APIError is an error response from the controller.
type APIError struct {
	StatusCode int
	// Code is the controller's own error code, such as ENTITY_NOT_FOUND. It may be empty.
	Code string
}

func newAPIError(status int, body []byte) *APIError {
	var payload struct {
		ErrorCode string `json:"errorCode"`
	}
	// The body is optional, so a failure to parse it only loses the code.
	_ = json.Unmarshal(body, &payload)
	return &APIError{StatusCode: status, Code: payload.ErrorCode}
}

func (e *APIError) Error() string {
	msg := fmt.Sprintf("controller responded %d %s", e.StatusCode, http.StatusText(e.StatusCode))
	if e.Code != "" {
		msg += " (" + e.Code + ")"
	}
	return msg
}
