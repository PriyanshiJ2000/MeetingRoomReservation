package service

import (
	"context"
	"errors"
	"meetingRoomReservation/domain"
	"meetingRoomReservation/repository"
	"sync"
	"time"

	"github.com/google/uuid"
)

type MeetingRoomReservationService interface {
	// admin room
	CreateRoom(ctx context.Context, room *domain.Room) error
	UpdateRoom(ctx context.Context, roomID string, room *domain.Room) error
	DeleteRoom(ctx context.Context, roomID string) error

	CreateMeeting(ctx context.Context, startDate time.Time, endDate time.Time, guests []*domain.Guest) error
	CreateMeetingWithRoomID(ctx context.Context, startDate time.Time, endDate time.Time, roomID string, guests []*domain.Guest) error

	AddGuestToMeeting(ctx context.Context, meetingSlotID string, guest *domain.Guest) error
	RemoveGuestFromMeeting(ctx context.Context, meetingSlotID string, guestEmail string) error

	GetAllMeetingsByGuestEmailAndDateRange(ctx context.Context, guestEmail string, startDate time.Time, endDate time.Time) ([]*domain.MeetingSlot, error)
	GetAllMeetingsByRoomIDAndDateRange(ctx context.Context, roomID string, startDate time.Time, endDate time.Time) ([]*domain.MeetingSlot, error)
}

type meetingRoomReservationService struct {
	meetingSlotRepository repository.MeetingSlotRepository
	roomRepository        repository.RoomRepository
	mu                    sync.RWMutex
}

func NewMeetingRoomReservationService(meetingSlotRepository repository.MeetingSlotRepository, roomRepository repository.RoomRepository) MeetingRoomReservationService {
	return &meetingRoomReservationService{
		meetingSlotRepository: meetingSlotRepository,
		roomRepository:        roomRepository,
		mu:                    sync.RWMutex{},
	}
}

func (s *meetingRoomReservationService) CreateMeeting(ctx context.Context, startDate time.Time, endDate time.Time, guests []*domain.Guest) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// check if room is available
	rooms, err := s.roomRepository.GetRoomsByCapacityAndStatus(ctx, len(guests), domain.RoomStatusAvailable)
	if err != nil {
		return err
	}
	if len(rooms) == 0 {
		return errors.New("no rooms available")
	}
	meetingSlot := &domain.MeetingSlot{
		ID:        uuid.New().String(),
		StartDate: startDate,
		EndDate:   endDate,
	}
	return s.meetingSlotRepository.CreateMeetingSlot(ctx, meetingSlot, guests)
}

func (s *meetingRoomReservationService) CreateMeetingWithRoomID(ctx context.Context, startDate time.Time, endDate time.Time, roomID string, guests []*domain.Guest) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// check if room is available
	room, err := s.roomRepository.GetRoom(ctx, roomID)
	if err != nil {
		return err
	}
	if room.Capacity < len(guests) {
		return errors.New("room capacity is not enough")
	}
	if room.Status != domain.RoomStatusAvailable {
		return errors.New("room is not available")
	}
	meetingSlot := &domain.MeetingSlot{
		ID:        uuid.New().String(),
		StartDate: startDate,
		EndDate:   endDate,
		RoomID:    roomID,
	}
	return s.meetingSlotRepository.CreateMeetingSlot(ctx, meetingSlot, guests)
}

func (s *meetingRoomReservationService) AddGuestToMeeting(ctx context.Context, meetingSlotID string, guest *domain.Guest) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.meetingSlotRepository.AddGuestToMeetingSlot(ctx, meetingSlotID, guest)
}

func (s *meetingRoomReservationService) RemoveGuestFromMeeting(ctx context.Context, meetingSlotID string, guestEmail string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.meetingSlotRepository.RemoveGuestFromMeetingSlot(ctx, meetingSlotID, guestEmail)
}

func (s *meetingRoomReservationService) GetAllMeetingsByGuestEmailAndDateRange(ctx context.Context, guestEmail string, startDate time.Time, endDate time.Time) ([]*domain.MeetingSlot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.meetingSlotRepository.GetMeetingSlotsByGuestEmailAndDateRange(ctx, guestEmail, startDate, endDate)
}

func (s *meetingRoomReservationService) GetAllMeetingsByRoomIDAndDateRange(ctx context.Context, roomID string, startDate time.Time, endDate time.Time) ([]*domain.MeetingSlot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.meetingSlotRepository.GetMeetingSlotsByRoomIDAndDateRange(ctx, roomID, startDate, endDate)
}

// admin
func (s *meetingRoomReservationService) CreateRoom(ctx context.Context, room *domain.Room) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.roomRepository.CreateRoom(ctx, room)
}

func (s *meetingRoomReservationService) UpdateRoom(ctx context.Context, roomID string, room *domain.Room) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.roomRepository.UpdateRoom(ctx, roomID, room)
}

func (s *meetingRoomReservationService) DeleteRoom(ctx context.Context, roomID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.roomRepository.DeleteRoom(ctx, roomID)
}
