package repository

import (
	"context"
	"errors"
	"meetingRoomReservation/domain"
	"sync"
	"time"
)

type MeetingSlotRepository interface {
	// create a meeting slot after checking room is available, add guests as well
	CreateMeetingSlot(ctx context.Context, meetingSlot *domain.MeetingSlot, guests []*domain.Guest) error
	UpdateMeetingSlot(ctx context.Context, id string, meetingSlot *domain.MeetingSlot, guests []*domain.Guest) error
	DeleteMeetingSlot(ctx context.Context, id string) error

	GetMeetingSlot(ctx context.Context, id string) (*domain.MeetingSlot, error)
	GetMeetingSlotsByRoomID(ctx context.Context, roomID string) ([]*domain.MeetingSlot, error)

	// fetch meeting slots by guest email
	GetMeetingSlotsByGuestEmail(ctx context.Context, guestEmail string) ([]*domain.MeetingSlot, error)

	// fetch meeting slots by guest email and date range
	GetMeetingSlotsByGuestEmailAndDateRange(ctx context.Context, guestEmail string, startDate time.Time, endDate time.Time) ([]*domain.MeetingSlot, error)

	// fetch meeting slots by room ID and date
	GetMeetingSlotsByRoomIDAndDate(ctx context.Context, roomID string, date time.Time) ([]*domain.MeetingSlot, error)

	// fetch meeting slots by room ID and date range
	GetMeetingSlotsByRoomIDAndDateRange(ctx context.Context, roomID string, startDate time.Time, endDate time.Time) ([]*domain.MeetingSlot, error)

	// add guest to meeting slot
	AddGuestToMeetingSlot(ctx context.Context, meetingSlotID string, guest *domain.Guest) error

	// remove guest from meeting slot
	RemoveGuestFromMeetingSlot(ctx context.Context, meetingSlotID string, guestEmail string) error

	// fetch guests by meeting slot ID
	GetGuestsByMeetingSlotID(ctx context.Context, meetingSlotID string) ([]*domain.Guest, error)

	// fetch meeting slots by date range
	GetMeetingSlotsByDateRange(ctx context.Context, startDate time.Time, endDate time.Time) ([]*domain.MeetingSlot, error)
}

type meetingSlotRepository struct {
	meetingSlots                     map[string]*domain.MeetingSlot                 // meeting slot id -> meeting slot
	meetingSlotsByRoomID             map[string][]*domain.MeetingSlot               // room id -> meeting slots
	meetingSlotsByGuestEmail         map[string]map[string]*domain.GuestMeetingSlot // guest email -> meeting slot id -> guest meeting slot
	guestMeetingSlotsByMeetingSlotID map[string][]*domain.GuestMeetingSlot          // meeting slot id -> guest meeting slots
	meetingSlotsByDate               map[string][]*domain.MeetingSlot               // date -> meeting slots
	meetingSlotsByDateRange          map[string][]*domain.MeetingSlot               // date range -> meeting slots
	mu                               sync.RWMutex
}

func NewMeetingSlotRepository() MeetingSlotRepository {
	return &meetingSlotRepository{
		meetingSlots:                     make(map[string]*domain.MeetingSlot),
		meetingSlotsByRoomID:             make(map[string][]*domain.MeetingSlot),
		meetingSlotsByGuestEmail:         make(map[string]map[string]*domain.GuestMeetingSlot),
		meetingSlotsByDate:               make(map[string][]*domain.MeetingSlot),
		meetingSlotsByDateRange:          make(map[string][]*domain.MeetingSlot),
		guestMeetingSlotsByMeetingSlotID: make(map[string][]*domain.GuestMeetingSlot),
		mu:                               sync.RWMutex{},
	}
}

func (r *meetingSlotRepository) CreateMeetingSlot(ctx context.Context, meetingSlot *domain.MeetingSlot, guests []*domain.Guest) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.meetingSlots[meetingSlot.ID] != nil {
		return errors.New("meeting slot already exists")
	}
	r.meetingSlots[meetingSlot.ID] = meetingSlot
	r.meetingSlotsByRoomID[meetingSlot.RoomID] = append(r.meetingSlotsByRoomID[meetingSlot.RoomID], meetingSlot)
	r.meetingSlotsByDate[meetingSlot.StartDate.Format("2006-01-02")] = append(r.meetingSlotsByDate[meetingSlot.StartDate.Format("2006-01-02")], meetingSlot)
	r.meetingSlotsByDateRange[meetingSlot.StartDate.Format("2006-01-02")+"-"+meetingSlot.EndDate.Format("2006-01-02")] = append(r.meetingSlotsByDateRange[meetingSlot.StartDate.Format("2006-01-02")+"-"+meetingSlot.EndDate.Format("2006-01-02")], meetingSlot)
	for _, guest := range guests {
		if r.meetingSlotsByGuestEmail[guest.Email] == nil {
			r.meetingSlotsByGuestEmail[guest.Email] = make(map[string]*domain.GuestMeetingSlot)
		}
		guestMeetingSlot := &domain.GuestMeetingSlot{
			GuestEmail:    guest.Email,
			MeetingSlotID: meetingSlot.ID,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}
		r.meetingSlotsByGuestEmail[guest.Email][meetingSlot.ID] = guestMeetingSlot
		r.guestMeetingSlotsByMeetingSlotID[meetingSlot.ID] = append(r.guestMeetingSlotsByMeetingSlotID[meetingSlot.ID], guestMeetingSlot)
	}
	return nil
}

func (r *meetingSlotRepository) UpdateMeetingSlot(ctx context.Context, id string, meetingSlot *domain.MeetingSlot, guests []*domain.Guest) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.meetingSlots[id] == nil {
		return errors.New("meeting slot not found")
	}
	r.meetingSlots[id] = meetingSlot
	r.meetingSlotsByRoomID[meetingSlot.RoomID] = append(r.meetingSlotsByRoomID[meetingSlot.RoomID], meetingSlot)
	r.meetingSlotsByDate[meetingSlot.StartDate.Format("2006-01-02")] = append(r.meetingSlotsByDate[meetingSlot.StartDate.Format("2006-01-02")], meetingSlot)
	r.meetingSlotsByDateRange[meetingSlot.StartDate.Format("2006-01-02")+"-"+meetingSlot.EndDate.Format("2006-01-02")] = append(r.meetingSlotsByDateRange[meetingSlot.StartDate.Format("2006-01-02")+"-"+meetingSlot.EndDate.Format("2006-01-02")], meetingSlot)
	// delete old guest meeting slots
	for _, guestSlot := range r.guestMeetingSlotsByMeetingSlotID[id] {
		delete(r.meetingSlotsByGuestEmail[guestSlot.GuestEmail], id)
	}
	delete(r.guestMeetingSlotsByMeetingSlotID, id)
	// add new guest meeting slots
	for _, guest := range guests {
		if r.meetingSlotsByGuestEmail[guest.Email] == nil {
			r.meetingSlotsByGuestEmail[guest.Email] = make(map[string]*domain.GuestMeetingSlot)
		}
		guestMeetingSlot := &domain.GuestMeetingSlot{
			GuestEmail:    guest.Email,
			MeetingSlotID: meetingSlot.ID,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}
		r.meetingSlotsByGuestEmail[guest.Email][meetingSlot.ID] = guestMeetingSlot
		r.guestMeetingSlotsByMeetingSlotID[meetingSlot.ID] = append(r.guestMeetingSlotsByMeetingSlotID[meetingSlot.ID], guestMeetingSlot)
	}
	return nil
}

func (r *meetingSlotRepository) DeleteMeetingSlot(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	meetingSlot, exists := r.meetingSlots[id]
	if !exists {
		return errors.New("meeting slot not found")
	}

	delete(r.meetingSlots, id)
	delete(r.meetingSlotsByRoomID, meetingSlot.RoomID)
	delete(r.meetingSlotsByDate, meetingSlot.StartDate.Format("2006-01-02"))
	delete(r.meetingSlotsByDateRange, meetingSlot.StartDate.Format("2006-01-02")+"-"+meetingSlot.EndDate.Format("2006-01-02"))
	// delete guest meeting slots for this meeting slot
	for _, guestSlot := range r.guestMeetingSlotsByMeetingSlotID[id] {
		delete(r.meetingSlotsByGuestEmail[guestSlot.GuestEmail], id)
	}
	delete(r.guestMeetingSlotsByMeetingSlotID, id)
	return nil
}

func (r *meetingSlotRepository) GetMeetingSlot(ctx context.Context, id string) (*domain.MeetingSlot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	meetingSlot, exists := r.meetingSlots[id]
	if !exists {
		return nil, errors.New("meeting slot not found")
	}
	return meetingSlot, nil
}

func (r *meetingSlotRepository) GetMeetingSlotsByRoomID(ctx context.Context, roomID string) ([]*domain.MeetingSlot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	meetingSlots, exists := r.meetingSlotsByRoomID[roomID]
	if !exists {
		return nil, errors.New("meeting slots not found")
	}
	return meetingSlots, nil
}

func (r *meetingSlotRepository) GetMeetingSlotsByGuestEmail(ctx context.Context, guestEmail string) ([]*domain.MeetingSlot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	guestMeetingSlots, exists := r.meetingSlotsByGuestEmail[guestEmail]
	if !exists {
		return nil, errors.New("meeting slots not found")
	}
	var meetingSlots []*domain.MeetingSlot
	for _, guestSlot := range guestMeetingSlots {
		if slot, ok := r.meetingSlots[guestSlot.MeetingSlotID]; ok {
			meetingSlots = append(meetingSlots, slot)
		}
	}
	return meetingSlots, nil
}

func (r *meetingSlotRepository) GetMeetingSlotsByRoomIDAndDate(ctx context.Context, roomID string, date time.Time) ([]*domain.MeetingSlot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	meetingSlots, exists := r.meetingSlotsByDate[date.Format("2006-01-02")]
	if !exists {
		return nil, errors.New("meeting slots not found")
	}
	var result []*domain.MeetingSlot
	for _, slot := range meetingSlots {
		if slot.RoomID == roomID {
			result = append(result, slot)
		}
	}
	return result, nil
}

func (r *meetingSlotRepository) GetMeetingSlotsByRoomIDAndDateRange(ctx context.Context, roomID string, startDate time.Time, endDate time.Time) ([]*domain.MeetingSlot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	meetingSlots, exists := r.meetingSlotsByDateRange[startDate.Format("2006-01-02")+"-"+endDate.Format("2006-01-02")]
	if !exists {
		return nil, errors.New("meeting slots not found")
	}
	var result []*domain.MeetingSlot
	for _, slot := range meetingSlots {
		if slot.RoomID == roomID {
			result = append(result, slot)
		}
	}
	return result, nil
}

func (r *meetingSlotRepository) AddGuestToMeetingSlot(ctx context.Context, meetingSlotID string, guest *domain.Guest) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.meetingSlots[meetingSlotID] == nil {
		return errors.New("meeting slot not found")
	}
	// initialize map if nil
	if r.meetingSlotsByGuestEmail[guest.Email] == nil {
		r.meetingSlotsByGuestEmail[guest.Email] = make(map[string]*domain.GuestMeetingSlot)
	}
	// check if guest is already in the meeting slot
	if r.meetingSlotsByGuestEmail[guest.Email][meetingSlotID] != nil {
		return errors.New("guest already in the meeting slot")
	}
	guestMeetingSlot := &domain.GuestMeetingSlot{
		GuestEmail:    guest.Email,
		MeetingSlotID: meetingSlotID,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	r.meetingSlotsByGuestEmail[guest.Email][meetingSlotID] = guestMeetingSlot
	r.guestMeetingSlotsByMeetingSlotID[meetingSlotID] = append(r.guestMeetingSlotsByMeetingSlotID[meetingSlotID], guestMeetingSlot)
	return nil
}

func (r *meetingSlotRepository) RemoveGuestFromMeetingSlot(ctx context.Context, meetingSlotID string, guestEmail string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.meetingSlots[meetingSlotID] == nil {
		return errors.New("meeting slot not found")
	}
	// check if guest is in the meeting slot
	if r.meetingSlotsByGuestEmail[guestEmail] == nil || r.meetingSlotsByGuestEmail[guestEmail][meetingSlotID] == nil {
		return errors.New("guest not in the meeting slot")
	}
	// remove from guest -> meeting slot map
	delete(r.meetingSlotsByGuestEmail[guestEmail], meetingSlotID)
	// remove from meeting slot -> guest meeting slots slice
	slots := r.guestMeetingSlotsByMeetingSlotID[meetingSlotID]
	for i, slot := range slots {
		if slot.GuestEmail == guestEmail {
			r.guestMeetingSlotsByMeetingSlotID[meetingSlotID] = append(slots[:i], slots[i+1:]...)
			break
		}
	}
	return nil
}

func (r *meetingSlotRepository) GetGuestsByMeetingSlotID(ctx context.Context, meetingSlotID string) ([]*domain.Guest, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	guestMeetingSlots, exists := r.guestMeetingSlotsByMeetingSlotID[meetingSlotID]
	if !exists {
		return nil, errors.New("guest meeting slots not found")
	}
	var guests []*domain.Guest
	for _, guestSlot := range guestMeetingSlots {
		guests = append(guests, &domain.Guest{Email: guestSlot.GuestEmail})
	}
	return guests, nil
}

func (r *meetingSlotRepository) GetMeetingSlotsByDateRange(ctx context.Context, startDate time.Time, endDate time.Time) ([]*domain.MeetingSlot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	meetingSlots, exists := r.meetingSlotsByDateRange[startDate.Format("2006-01-02")+"-"+endDate.Format("2006-01-02")]
	if !exists {
		return nil, errors.New("meeting slots not found")
	}
	return meetingSlots, nil
}

func (r *meetingSlotRepository) GetMeetingSlotsByDate(ctx context.Context, date time.Time) ([]*domain.MeetingSlot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	meetingSlots, exists := r.meetingSlotsByDate[date.Format("2006-01-02")]
	if !exists {
		return nil, errors.New("meeting slots not found")
	}
	return meetingSlots, nil
}

func (r *meetingSlotRepository) GetMeetingSlotsByGuestEmailAndDateRange(ctx context.Context, guestEmail string, startDate time.Time, endDate time.Time) ([]*domain.MeetingSlot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	guestMeetingSlots, exists := r.meetingSlotsByGuestEmail[guestEmail]
	if !exists {
		return nil, errors.New("meeting slots not found")
	}
	var result []*domain.MeetingSlot
	for _, guestSlot := range guestMeetingSlots {
		slot, ok := r.meetingSlots[guestSlot.MeetingSlotID]
		if ok && !slot.StartDate.Before(startDate) && !slot.EndDate.After(endDate) {
			result = append(result, slot)
		}
	}
	return result, nil
}
