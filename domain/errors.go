package domain

import "fmt"

// Custom error types for better error handling

// ErrRoomNotFound is returned when a room is not found
type ErrRoomNotFound struct {
	RoomID string
}

func (e ErrRoomNotFound) Error() string {
	return fmt.Sprintf("room not found: %s", e.RoomID)
}

// ErrRoomAlreadyExists is returned when trying to create a room that already exists
type ErrRoomAlreadyExists struct {
	RoomID string
}

func (e ErrRoomAlreadyExists) Error() string {
	return fmt.Sprintf("room already exists: %s", e.RoomID)
}

// ErrRoomNotAvailable is returned when a room is not available for booking
type ErrRoomNotAvailable struct {
	RoomID string
	Status RoomStatus
}

func (e ErrRoomNotAvailable) Error() string {
	return fmt.Sprintf("room %s is not available (status: %s)", e.RoomID, e.Status)
}

// ErrRoomCapacityExceeded is returned when guest count exceeds room capacity
type ErrRoomCapacityExceeded struct {
	RoomID     string
	Capacity   int
	GuestCount int
}

func (e ErrRoomCapacityExceeded) Error() string {
	return fmt.Sprintf("room %s capacity (%d) exceeded by guest count (%d)", e.RoomID, e.Capacity, e.GuestCount)
}

// ErrNoRoomsAvailable is returned when no rooms match the criteria
type ErrNoRoomsAvailable struct {
	RequiredCapacity int
}

func (e ErrNoRoomsAvailable) Error() string {
	return fmt.Sprintf("no available rooms with capacity >= %d", e.RequiredCapacity)
}

// ErrMeetingSlotNotFound is returned when a meeting slot is not found
type ErrMeetingSlotNotFound struct {
	MeetingSlotID string
}

func (e ErrMeetingSlotNotFound) Error() string {
	return fmt.Sprintf("meeting slot not found: %s", e.MeetingSlotID)
}

// ErrMeetingSlotAlreadyExists is returned when trying to create a duplicate meeting slot
type ErrMeetingSlotAlreadyExists struct {
	MeetingSlotID string
}

func (e ErrMeetingSlotAlreadyExists) Error() string {
	return fmt.Sprintf("meeting slot already exists: %s", e.MeetingSlotID)
}

// ErrTimeSlotConflict is returned when there's a scheduling conflict
type ErrTimeSlotConflict struct {
	RoomID            string
	ConflictingSlotID string
	RequestedStart    string
	RequestedEnd      string
	ExistingStart     string
	ExistingEnd       string
}

func (e ErrTimeSlotConflict) Error() string {
	return fmt.Sprintf("time slot conflict in room %s: requested %s-%s conflicts with existing meeting %s (%s-%s)",
		e.RoomID, e.RequestedStart, e.RequestedEnd, e.ConflictingSlotID, e.ExistingStart, e.ExistingEnd)
}

// ErrGuestAlreadyInMeeting is returned when guest is already in the meeting
type ErrGuestAlreadyInMeeting struct {
	GuestEmail    string
	MeetingSlotID string
}

func (e ErrGuestAlreadyInMeeting) Error() string {
	return fmt.Sprintf("guest %s is already in meeting %s", e.GuestEmail, e.MeetingSlotID)
}

// ErrGuestNotInMeeting is returned when trying to remove a guest not in the meeting
type ErrGuestNotInMeeting struct {
	GuestEmail    string
	MeetingSlotID string
}

func (e ErrGuestNotInMeeting) Error() string {
	return fmt.Sprintf("guest %s is not in meeting %s", e.GuestEmail, e.MeetingSlotID)
}

// ErrMeetingAlreadyCancelled is returned when trying to cancel an already cancelled meeting
type ErrMeetingAlreadyCancelled struct {
	MeetingSlotID string
}

func (e ErrMeetingAlreadyCancelled) Error() string {
	return fmt.Sprintf("meeting %s is already cancelled", e.MeetingSlotID)
}

// ErrInvalidTimeRange is returned when end time is before start time
type ErrInvalidTimeRange struct {
	Start string
	End   string
}

func (e ErrInvalidTimeRange) Error() string {
	return fmt.Sprintf("invalid time range: end time %s is before start time %s", e.End, e.Start)
}

// ErrUnauthorized is returned when user doesn't have permission
type ErrUnauthorized struct {
	UserEmail string
	Action    string
	Resource  string
}

func (e ErrUnauthorized) Error() string {
	return fmt.Sprintf("user %s is not authorized to %s %s", e.UserEmail, e.Action, e.Resource)
}
