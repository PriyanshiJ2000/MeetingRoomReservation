package domain

import (
	"errors"
	"time"
)

type Room struct {
	ID       string
	Name     string
	Capacity int
	Location string
	Status   RoomStatus
}

type RoomStatus string

const (
	RoomStatusAvailable   RoomStatus = "available"
	RoomStatusReserved    RoomStatus = "reserved"
	RoomStatusOccupied    RoomStatus = "occupied"
	RoomStatusMaintenance RoomStatus = "maintenance"
)

func (s RoomStatus) Validate() error {
	switch s {
	case RoomStatusAvailable, RoomStatusReserved, RoomStatusOccupied, RoomStatusMaintenance:
		return nil
	default:
		return errors.New("invalid room status")
	}
}

type MeetingSlot struct {
	ID        string
	RoomID    string
	StartDate time.Time
	EndDate   time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
	Status    MeetingSlotStatus
}

type Guest struct {
	Name  string
	Email string // primary identifier
	Phone string
}

type GuestMeetingSlot struct {
	GuestEmail    string // guest identifier
	MeetingSlotID string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type MeetingSlotStatus string

const (
	MeetingSlotStatusPending   MeetingSlotStatus = "pending"
	MeetingSlotStatusConfirmed MeetingSlotStatus = "confirmed"
	MeetingSlotStatusCancelled MeetingSlotStatus = "cancelled"
)
