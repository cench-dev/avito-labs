package kafka

import (
	"fmt"
	"math"

	"github.com/google/uuid"
)

type CreateTripCommand struct {
	CommandID  string      `json:"command_id"`
	TripID     string      `json:"trip_id"`
	UserID     string      `json:"user_id"`
	DriverID   string      `json:"driver_id"`
	StartPoint Coordinates `json:"start_point"`
	EndPoint   Coordinates `json:"end_point"`
	Price      int64       `json:"price"`
}

type Coordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func (c CreateTripCommand) Validate() error {
	if _, err := uuid.Parse(c.CommandID); err != nil {
		return fmt.Errorf("invalid command_id: %w", err)
	}
	if _, err := uuid.Parse(c.TripID); err != nil {
		return fmt.Errorf("invalid trip_id: %w", err)
	}
	if _, err := uuid.Parse(c.UserID); err != nil {
		return fmt.Errorf("invalid user_id: %w", err)
	}
	if _, err := uuid.Parse(c.DriverID); err != nil {
		return fmt.Errorf("invalid driver_id: %w", err)
	}

	if c.Price < 0 {
		return fmt.Errorf("price must not be negative")
	}

	if math.IsNaN(c.StartPoint.Latitude) ||
		math.IsInf(c.StartPoint.Latitude, 0) ||
		c.StartPoint.Latitude < -90 ||
		c.StartPoint.Latitude > 90 {
		return fmt.Errorf("invalid start latitude")
	}

	if math.IsNaN(c.StartPoint.Longitude) ||
		math.IsInf(c.StartPoint.Longitude, 0) ||
		c.StartPoint.Longitude < -180 ||
		c.StartPoint.Longitude > 180 {
		return fmt.Errorf("invalid start longitude")
	}

	if math.IsNaN(c.EndPoint.Latitude) ||
		math.IsInf(c.EndPoint.Latitude, 0) ||
		c.EndPoint.Latitude < -90 ||
		c.EndPoint.Latitude > 90 {
		return fmt.Errorf("invalid end latitude")
	}

	if math.IsNaN(c.EndPoint.Longitude) ||
		math.IsInf(c.EndPoint.Longitude, 0) ||
		c.EndPoint.Longitude < -180 ||
		c.EndPoint.Longitude > 180 {
		return fmt.Errorf("invalid end longitude")
	}

	return nil
}
