package service

import (
	"context"
	"meetingRoomReservation/domain"
	"meetingRoomReservation/repository"
	"time"

	"github.com/google/uuid"
)

type MeetingRoomReservationService interface {
	// Admin room operations
	CreateRoom(ctx context.Context, room *domain.Room) error
	UpdateRoom(ctx context.Context, roomID string, room *domain.Room) error
	DeleteRoom(ctx context.Context, roomID string) error
	GetRoom(ctx context.Context, roomID string) (*domain.Room, error)
	GetAllRooms(ctx context.Context) ([]*domain.Room, error)

	// Meeting operations
	CreateMeeting(ctx context.Context, title, description string, startTime, endTime time.Time, organizerEmail string, guests []*domain.Guest) (*domain.MeetingSlot, error)
	CreateMeetingWithRoomID(ctx context.Context, title, description string, startTime, endTime time.Time, roomID, organizerEmail string, guests []*domain.Guest) (*domain.MeetingSlot, error)
	UpdateMeeting(ctx context.Context, meetingSlotID string, title, description string, startTime, endTime time.Time, organizerEmail string, guests []*domain.Guest) error
	CancelMeeting(ctx context.Context, meetingSlotID, requesterEmail string) error
	GetMeeting(ctx context.Context, meetingSlotID string) (*domain.MeetingSlot, error)

	// Guest operations
	AddGuestToMeeting(ctx context.Context, meetingSlotID string, guest *domain.Guest) error
	RemoveGuestFromMeeting(ctx context.Context, meetingSlotID string, guestEmail string) error
	GetGuestsForMeeting(ctx context.Context, meetingSlotID string) ([]*domain.GuestMeetingSlot, error)

	// Query operations
	GetMeetingsByGuestEmailAndDateRange(ctx context.Context, guestEmail string, startTime, endTime time.Time) ([]*domain.MeetingSlot, error)
	GetMeetingsByRoomIDAndDateRange(ctx context.Context, roomID string, startTime, endTime time.Time) ([]*domain.MeetingSlot, error)
	GetMeetingsByOrganizer(ctx context.Context, organizerEmail string) ([]*domain.MeetingSlot, error)
	GetAvailableRooms(ctx context.Context, capacity int, startTime, endTime time.Time) ([]*domain.Room, error)

	// Check for conflicts
	CheckRoomAvailability(ctx context.Context, roomID string, startTime, endTime time.Time) (bool, *domain.MeetingSlot, error)
}

type meetingRoomReservationService struct {
	meetingSlotRepository repository.MeetingSlotRepository
	roomRepository        repository.RoomRepository
	// No mutex here - repositories handle their own concurrency
}

func NewMeetingRoomReservationService(meetingSlotRepository repository.MeetingSlotRepository, roomRepository repository.RoomRepository) MeetingRoomReservationService {
	return &meetingRoomReservationService{
		meetingSlotRepository: meetingSlotRepository,
		roomRepository:        roomRepository,
	}
}

// validateTimeRange validates that end time is after start time
func validateTimeRange(startTime, endTime time.Time) error {
	if !endTime.After(startTime) {
		return domain.ErrInvalidTimeRange{
			Start: startTime.Format("2006-01-02 15:04"),
			End:   endTime.Format("2006-01-02 15:04"),
		}
	}
	return nil
}

// CreateMeeting creates a meeting with automatic room assignment
func (s *meetingRoomReservationService) CreateMeeting(ctx context.Context, title, description string, startTime, endTime time.Time, organizerEmail string, guests []*domain.Guest) (*domain.MeetingSlot, error) {
	if err := validateTimeRange(startTime, endTime); err != nil {
		return nil, err
	}

	// Get all available rooms with sufficient capacity
	requiredCapacity := len(guests) + 1 // +1 for organizer
	rooms, err := s.roomRepository.GetRoomsByCapacityAndStatus(ctx, requiredCapacity, domain.RoomStatusAvailable)
	if err != nil {
		return nil, err
	}

	if len(rooms) == 0 {
		return nil, domain.ErrNoRoomsAvailable{RequiredCapacity: requiredCapacity}
	}

	// Find a room without conflicts
	var selectedRoom *domain.Room
	for _, room := range rooms {
		hasConflict, _, err := s.meetingSlotRepository.HasTimeConflict(ctx, room.ID, startTime, endTime, "")
		if err != nil {
			return nil, err
		}
		if !hasConflict {
			selectedRoom = room
			break
		}
	}

	if selectedRoom == nil {
		return nil, domain.ErrNoRoomsAvailable{RequiredCapacity: requiredCapacity}
	}

	meetingSlot := &domain.MeetingSlot{
		ID:             uuid.New().String(),
		Title:          title,
		Description:    description,
		RoomID:         selectedRoom.ID, // Properly assign the room!
		OrganizerEmail: organizerEmail,
		StartTime:      startTime,
		EndTime:        endTime,
		Status:         domain.MeetingSlotStatusConfirmed,
	}

	if err := s.meetingSlotRepository.CreateMeetingSlot(ctx, meetingSlot, guests); err != nil {
		return nil, err
	}

	return meetingSlot, nil
}

// CreateMeetingWithRoomID creates a meeting in a specific room
func (s *meetingRoomReservationService) CreateMeetingWithRoomID(ctx context.Context, title, description string, startTime, endTime time.Time, roomID, organizerEmail string, guests []*domain.Guest) (*domain.MeetingSlot, error) {
	if err := validateTimeRange(startTime, endTime); err != nil {
		return nil, err
	}

	// Validate room exists and is available
	room, err := s.roomRepository.GetRoom(ctx, roomID)
	if err != nil {
		return nil, err
	}

	guestCount := len(guests) + 1 // +1 for organizer
	if room.Capacity < guestCount {
		return nil, domain.ErrRoomCapacityExceeded{
			RoomID:     roomID,
			Capacity:   room.Capacity,
			GuestCount: guestCount,
		}
	}

	if room.Status != domain.RoomStatusAvailable {
		return nil, domain.ErrRoomNotAvailable{RoomID: roomID, Status: room.Status}
	}

	// Check for time conflicts (repository will also check, but we do it here for better error message)
	hasConflict, conflictingSlot, err := s.meetingSlotRepository.HasTimeConflict(ctx, roomID, startTime, endTime, "")
	if err != nil {
		return nil, err
	}
	if hasConflict {
		return nil, domain.ErrTimeSlotConflict{
			RoomID:            roomID,
			ConflictingSlotID: conflictingSlot.ID,
			RequestedStart:    startTime.Format("2006-01-02 15:04"),
			RequestedEnd:      endTime.Format("2006-01-02 15:04"),
			ExistingStart:     conflictingSlot.StartTime.Format("2006-01-02 15:04"),
			ExistingEnd:       conflictingSlot.EndTime.Format("2006-01-02 15:04"),
		}
	}

	meetingSlot := &domain.MeetingSlot{
		ID:             uuid.New().String(),
		Title:          title,
		Description:    description,
		RoomID:         roomID,
		OrganizerEmail: organizerEmail,
		StartTime:      startTime,
		EndTime:        endTime,
		Status:         domain.MeetingSlotStatusConfirmed,
	}

	if err := s.meetingSlotRepository.CreateMeetingSlot(ctx, meetingSlot, guests); err != nil {
		return nil, err
	}

	return meetingSlot, nil
}

// UpdateMeeting updates an existing meeting (only organizer can update)
func (s *meetingRoomReservationService) UpdateMeeting(ctx context.Context, meetingSlotID string, title, description string, startTime, endTime time.Time, requesterEmail string, guests []*domain.Guest) error {
	if err := validateTimeRange(startTime, endTime); err != nil {
		return err
	}

	// Get existing meeting
	existingMeeting, err := s.meetingSlotRepository.GetMeetingSlot(ctx, meetingSlotID)
	if err != nil {
		return err
	}

	// Check authorization - only organizer can update
	if existingMeeting.OrganizerEmail != requesterEmail {
		return domain.ErrUnauthorized{
			UserEmail: requesterEmail,
			Action:    "update",
			Resource:  "meeting " + meetingSlotID,
		}
	}

	// Update the meeting slot
	updatedSlot := &domain.MeetingSlot{
		ID:             meetingSlotID,
		Title:          title,
		Description:    description,
		RoomID:         existingMeeting.RoomID,
		OrganizerEmail: existingMeeting.OrganizerEmail,
		StartTime:      startTime,
		EndTime:        endTime,
		Status:         existingMeeting.Status,
	}

	return s.meetingSlotRepository.UpdateMeetingSlot(ctx, meetingSlotID, updatedSlot, guests)
}

// CancelMeeting cancels a meeting (only organizer can cancel)
func (s *meetingRoomReservationService) CancelMeeting(ctx context.Context, meetingSlotID, requesterEmail string) error {
	// Get existing meeting
	existingMeeting, err := s.meetingSlotRepository.GetMeetingSlot(ctx, meetingSlotID)
	if err != nil {
		return err
	}

	// Check authorization - only organizer can cancel
	if existingMeeting.OrganizerEmail != requesterEmail {
		return domain.ErrUnauthorized{
			UserEmail: requesterEmail,
			Action:    "cancel",
			Resource:  "meeting " + meetingSlotID,
		}
	}

	return s.meetingSlotRepository.CancelMeetingSlot(ctx, meetingSlotID)
}

// GetMeeting retrieves a meeting by ID
func (s *meetingRoomReservationService) GetMeeting(ctx context.Context, meetingSlotID string) (*domain.MeetingSlot, error) {
	return s.meetingSlotRepository.GetMeetingSlot(ctx, meetingSlotID)
}

// AddGuestToMeeting adds a guest to an existing meeting
func (s *meetingRoomReservationService) AddGuestToMeeting(ctx context.Context, meetingSlotID string, guest *domain.Guest) error {
	return s.meetingSlotRepository.AddGuestToMeetingSlot(ctx, meetingSlotID, guest)
}

// RemoveGuestFromMeeting removes a guest from an existing meeting
func (s *meetingRoomReservationService) RemoveGuestFromMeeting(ctx context.Context, meetingSlotID string, guestEmail string) error {
	return s.meetingSlotRepository.RemoveGuestFromMeetingSlot(ctx, meetingSlotID, guestEmail)
}

// GetGuestsForMeeting returns all guests for a meeting
func (s *meetingRoomReservationService) GetGuestsForMeeting(ctx context.Context, meetingSlotID string) ([]*domain.GuestMeetingSlot, error) {
	return s.meetingSlotRepository.GetGuestsByMeetingSlotID(ctx, meetingSlotID)
}

// GetMeetingsByGuestEmailAndDateRange returns all meetings for a guest in a date range
func (s *meetingRoomReservationService) GetMeetingsByGuestEmailAndDateRange(ctx context.Context, guestEmail string, startTime, endTime time.Time) ([]*domain.MeetingSlot, error) {
	return s.meetingSlotRepository.GetMeetingSlotsByGuestEmailAndDateRange(ctx, guestEmail, startTime, endTime)
}

// GetMeetingsByRoomIDAndDateRange returns all meetings for a room in a date range
func (s *meetingRoomReservationService) GetMeetingsByRoomIDAndDateRange(ctx context.Context, roomID string, startTime, endTime time.Time) ([]*domain.MeetingSlot, error) {
	return s.meetingSlotRepository.GetMeetingSlotsByRoomIDAndDateRange(ctx, roomID, startTime, endTime)
}

// GetMeetingsByOrganizer returns all meetings organized by a user
func (s *meetingRoomReservationService) GetMeetingsByOrganizer(ctx context.Context, organizerEmail string) ([]*domain.MeetingSlot, error) {
	return s.meetingSlotRepository.GetMeetingSlotsByOrganizer(ctx, organizerEmail)
}

// GetAvailableRooms returns rooms available for a given time slot
func (s *meetingRoomReservationService) GetAvailableRooms(ctx context.Context, capacity int, startTime, endTime time.Time) ([]*domain.Room, error) {
	// Get all rooms with sufficient capacity
	rooms, err := s.roomRepository.GetRoomsByCapacityAndStatus(ctx, capacity, domain.RoomStatusAvailable)
	if err != nil {
		return nil, err
	}

	// Filter out rooms with conflicts
	var availableRooms []*domain.Room
	for _, room := range rooms {
		hasConflict, _, err := s.meetingSlotRepository.HasTimeConflict(ctx, room.ID, startTime, endTime, "")
		if err != nil {
			return nil, err
		}
		if !hasConflict {
			availableRooms = append(availableRooms, room)
		}
	}

	return availableRooms, nil
}

// CheckRoomAvailability checks if a room is available for a given time slot
func (s *meetingRoomReservationService) CheckRoomAvailability(ctx context.Context, roomID string, startTime, endTime time.Time) (bool, *domain.MeetingSlot, error) {
	// Check room exists and is available
	room, err := s.roomRepository.GetRoom(ctx, roomID)
	if err != nil {
		return false, nil, err
	}

	if room.Status != domain.RoomStatusAvailable {
		return false, nil, nil
	}

	hasConflict, conflictingSlot, err := s.meetingSlotRepository.HasTimeConflict(ctx, roomID, startTime, endTime, "")
	if err != nil {
		return false, nil, err
	}

	return !hasConflict, conflictingSlot, nil
}

// Admin operations

// CreateRoom creates a new room
func (s *meetingRoomReservationService) CreateRoom(ctx context.Context, room *domain.Room) error {
	return s.roomRepository.CreateRoom(ctx, room)
}

// UpdateRoom updates an existing room
func (s *meetingRoomReservationService) UpdateRoom(ctx context.Context, roomID string, room *domain.Room) error {
	return s.roomRepository.UpdateRoom(ctx, roomID, room)
}

// DeleteRoom deletes a room
func (s *meetingRoomReservationService) DeleteRoom(ctx context.Context, roomID string) error {
	return s.roomRepository.DeleteRoom(ctx, roomID)
}

// GetRoom retrieves a room by ID
func (s *meetingRoomReservationService) GetRoom(ctx context.Context, roomID string) (*domain.Room, error) {
	return s.roomRepository.GetRoom(ctx, roomID)
}

// GetAllRooms returns all rooms
func (s *meetingRoomReservationService) GetAllRooms(ctx context.Context) ([]*domain.Room, error) {
	return s.roomRepository.GetAllRooms(ctx)
}
