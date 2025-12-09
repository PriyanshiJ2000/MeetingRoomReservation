package domain

import (
	"time"
)

type Room struct {
	ID        string
	Name      string
	Capacity  int
	Location  string
	Floor     int
	Amenities []string // projector, whiteboard, video conferencing, etc.
	Status    RoomStatus
}

type RoomStatus string

const (
	RoomStatusAvailable   RoomStatus = "available"
	RoomStatusReserved    RoomStatus = "reserved"
	RoomStatusOccupied    RoomStatus = "occupied"
	RoomStatusMaintenance RoomStatus = "maintenance"
)

func (s RoomStatus) Validate() bool {
	switch s {
	case RoomStatusAvailable, RoomStatusReserved, RoomStatusOccupied, RoomStatusMaintenance:
		return true
	default:
		return false
	}
}

type MeetingSlot struct {
	ID             string
	Title          string // Meeting title
	Description    string // Meeting description
	RoomID         string
	OrganizerEmail string    // Who created/owns this meeting
	StartTime      time.Time // Renamed from StartDate for clarity
	EndTime        time.Time // Renamed from EndDate for clarity
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Status         MeetingSlotStatus
}

// IsOverlapping checks if this meeting slot overlaps with the given time range
func (m *MeetingSlot) IsOverlapping(start, end time.Time) bool {
	return m.StartTime.Before(end) && m.EndTime.After(start)
}

// IsCancelled checks if the meeting is cancelled
func (m *MeetingSlot) IsCancelled() bool {
	return m.Status == MeetingSlotStatusCancelled
}

type Guest struct {
	Name  string
	Email string // primary identifier
	Phone string
}

type GuestMeetingSlot struct {
	GuestEmail    string // guest identifier
	MeetingSlotID string
	Status        GuestResponseStatus // accepted, declined, tentative
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type MeetingSlotStatus string

const (
	MeetingSlotStatusPending   MeetingSlotStatus = "pending"
	MeetingSlotStatusConfirmed MeetingSlotStatus = "confirmed"
	MeetingSlotStatusCancelled MeetingSlotStatus = "cancelled"
)

func (s MeetingSlotStatus) Validate() bool {
	switch s {
	case MeetingSlotStatusPending, MeetingSlotStatusConfirmed, MeetingSlotStatusCancelled:
		return true
	default:
		return false
	}
}

type GuestResponseStatus string

const (
	GuestResponsePending   GuestResponseStatus = "pending"
	GuestResponseAccepted  GuestResponseStatus = "accepted"
	GuestResponseDeclined  GuestResponseStatus = "declined"
	GuestResponseTentative GuestResponseStatus = "tentative"
)
