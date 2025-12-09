package repository

import (
	"context"
	"meetingRoomReservation/domain"
	"sync"
	"time"
)

type MeetingSlotRepository interface {
	// Create a meeting slot after checking for conflicts
	CreateMeetingSlot(ctx context.Context, meetingSlot *domain.MeetingSlot, guests []*domain.Guest) error
	UpdateMeetingSlot(ctx context.Context, id string, meetingSlot *domain.MeetingSlot, guests []*domain.Guest) error
	DeleteMeetingSlot(ctx context.Context, id string) error

	// Cancel a meeting (soft delete)
	CancelMeetingSlot(ctx context.Context, id string) error

	GetMeetingSlot(ctx context.Context, id string) (*domain.MeetingSlot, error)
	GetMeetingSlotsByRoomID(ctx context.Context, roomID string) ([]*domain.MeetingSlot, error)

	// Check if there's a time conflict for a room
	HasTimeConflict(ctx context.Context, roomID string, startTime, endTime time.Time, excludeMeetingID string) (bool, *domain.MeetingSlot, error)

	// Fetch meeting slots by guest email
	GetMeetingSlotsByGuestEmail(ctx context.Context, guestEmail string) ([]*domain.MeetingSlot, error)

	// Fetch meeting slots by guest email and date range (proper overlap query)
	GetMeetingSlotsByGuestEmailAndDateRange(ctx context.Context, guestEmail string, startTime time.Time, endTime time.Time) ([]*domain.MeetingSlot, error)

	// Fetch meeting slots by room ID and date range (proper overlap query)
	GetMeetingSlotsByRoomIDAndDateRange(ctx context.Context, roomID string, startTime time.Time, endTime time.Time) ([]*domain.MeetingSlot, error)

	// Add guest to meeting slot
	AddGuestToMeetingSlot(ctx context.Context, meetingSlotID string, guest *domain.Guest) error

	// Remove guest from meeting slot
	RemoveGuestFromMeetingSlot(ctx context.Context, meetingSlotID string, guestEmail string) error

	// Fetch guests by meeting slot ID
	GetGuestsByMeetingSlotID(ctx context.Context, meetingSlotID string) ([]*domain.GuestMeetingSlot, error)

	// Fetch all meeting slots in a date range (proper overlap query)
	GetMeetingSlotsByDateRange(ctx context.Context, startTime time.Time, endTime time.Time) ([]*domain.MeetingSlot, error)

	// Get meetings by organizer
	GetMeetingSlotsByOrganizer(ctx context.Context, organizerEmail string) ([]*domain.MeetingSlot, error)
}

type meetingSlotRepository struct {
	meetingSlots                     map[string]*domain.MeetingSlot                 // meeting slot id -> meeting slot
	meetingSlotsByRoomID             map[string]map[string]*domain.MeetingSlot      // room id -> meeting slot id -> meeting slot
	meetingSlotsByGuestEmail         map[string]map[string]*domain.GuestMeetingSlot // guest email -> meeting slot id -> guest meeting slot
	guestMeetingSlotsByMeetingSlotID map[string]map[string]*domain.GuestMeetingSlot // meeting slot id -> guest email -> guest meeting slot
	meetingSlotsByOrganizer          map[string]map[string]*domain.MeetingSlot      // organizer email -> meeting slot id -> meeting slot
	mu                               sync.RWMutex
}

func NewMeetingSlotRepository() MeetingSlotRepository {
	return &meetingSlotRepository{
		meetingSlots:                     make(map[string]*domain.MeetingSlot),
		meetingSlotsByRoomID:             make(map[string]map[string]*domain.MeetingSlot),
		meetingSlotsByGuestEmail:         make(map[string]map[string]*domain.GuestMeetingSlot),
		guestMeetingSlotsByMeetingSlotID: make(map[string]map[string]*domain.GuestMeetingSlot),
		meetingSlotsByOrganizer:          make(map[string]map[string]*domain.MeetingSlot),
		mu:                               sync.RWMutex{},
	}
}

// HasTimeConflict checks if there's an overlapping meeting in the room
// excludeMeetingID is used when updating a meeting to exclude itself from conflict check
func (r *meetingSlotRepository) HasTimeConflict(ctx context.Context, roomID string, startTime, endTime time.Time, excludeMeetingID string) (bool, *domain.MeetingSlot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	roomSlots, exists := r.meetingSlotsByRoomID[roomID]
	if !exists {
		return false, nil, nil
	}

	for _, slot := range roomSlots {
		// Skip cancelled meetings and the meeting being updated
		if slot.IsCancelled() || slot.ID == excludeMeetingID {
			continue
		}
		// Check for overlap: new meeting starts before existing ends AND new meeting ends after existing starts
		if slot.IsOverlapping(startTime, endTime) {
			return true, slot, nil
		}
	}
	return false, nil, nil
}

func (r *meetingSlotRepository) CreateMeetingSlot(ctx context.Context, meetingSlot *domain.MeetingSlot, guests []*domain.Guest) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Check if meeting slot already exists
	if _, exists := r.meetingSlots[meetingSlot.ID]; exists {
		return domain.ErrMeetingSlotAlreadyExists{MeetingSlotID: meetingSlot.ID}
	}

	// Check for time conflicts (within lock to ensure atomicity)
	if roomSlots, exists := r.meetingSlotsByRoomID[meetingSlot.RoomID]; exists {
		for _, slot := range roomSlots {
			if slot.IsCancelled() {
				continue
			}
			if slot.IsOverlapping(meetingSlot.StartTime, meetingSlot.EndTime) {
				return domain.ErrTimeSlotConflict{
					RoomID:            meetingSlot.RoomID,
					ConflictingSlotID: slot.ID,
					RequestedStart:    meetingSlot.StartTime.Format("2006-01-02 15:04"),
					RequestedEnd:      meetingSlot.EndTime.Format("2006-01-02 15:04"),
					ExistingStart:     slot.StartTime.Format("2006-01-02 15:04"),
					ExistingEnd:       slot.EndTime.Format("2006-01-02 15:04"),
				}
			}
		}
	}

	// Set timestamps
	now := time.Now()
	meetingSlot.CreatedAt = now
	meetingSlot.UpdatedAt = now
	if meetingSlot.Status == "" {
		meetingSlot.Status = domain.MeetingSlotStatusPending
	}

	// Store the meeting slot
	r.meetingSlots[meetingSlot.ID] = meetingSlot

	// Index by room ID
	if r.meetingSlotsByRoomID[meetingSlot.RoomID] == nil {
		r.meetingSlotsByRoomID[meetingSlot.RoomID] = make(map[string]*domain.MeetingSlot)
	}
	r.meetingSlotsByRoomID[meetingSlot.RoomID][meetingSlot.ID] = meetingSlot

	// Index by organizer
	if r.meetingSlotsByOrganizer[meetingSlot.OrganizerEmail] == nil {
		r.meetingSlotsByOrganizer[meetingSlot.OrganizerEmail] = make(map[string]*domain.MeetingSlot)
	}
	r.meetingSlotsByOrganizer[meetingSlot.OrganizerEmail][meetingSlot.ID] = meetingSlot

	// Add guests
	r.guestMeetingSlotsByMeetingSlotID[meetingSlot.ID] = make(map[string]*domain.GuestMeetingSlot)
	for _, guest := range guests {
		r.addGuestInternal(meetingSlot.ID, guest, now)
	}

	return nil
}

// addGuestInternal adds a guest without locking (called from within locked methods)
func (r *meetingSlotRepository) addGuestInternal(meetingSlotID string, guest *domain.Guest, now time.Time) {
	if r.meetingSlotsByGuestEmail[guest.Email] == nil {
		r.meetingSlotsByGuestEmail[guest.Email] = make(map[string]*domain.GuestMeetingSlot)
	}

	guestMeetingSlot := &domain.GuestMeetingSlot{
		GuestEmail:    guest.Email,
		MeetingSlotID: meetingSlotID,
		Status:        domain.GuestResponsePending,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	r.meetingSlotsByGuestEmail[guest.Email][meetingSlotID] = guestMeetingSlot
	r.guestMeetingSlotsByMeetingSlotID[meetingSlotID][guest.Email] = guestMeetingSlot
}

func (r *meetingSlotRepository) UpdateMeetingSlot(ctx context.Context, id string, meetingSlot *domain.MeetingSlot, guests []*domain.Guest) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existingSlot, exists := r.meetingSlots[id]
	if !exists {
		return domain.ErrMeetingSlotNotFound{MeetingSlotID: id}
	}

	// Check for time conflicts (excluding this meeting)
	if roomSlots, exists := r.meetingSlotsByRoomID[meetingSlot.RoomID]; exists {
		for slotID, slot := range roomSlots {
			if slotID == id || slot.IsCancelled() {
				continue
			}
			if slot.IsOverlapping(meetingSlot.StartTime, meetingSlot.EndTime) {
				return domain.ErrTimeSlotConflict{
					RoomID:            meetingSlot.RoomID,
					ConflictingSlotID: slot.ID,
					RequestedStart:    meetingSlot.StartTime.Format("2006-01-02 15:04"),
					RequestedEnd:      meetingSlot.EndTime.Format("2006-01-02 15:04"),
					ExistingStart:     slot.StartTime.Format("2006-01-02 15:04"),
					ExistingEnd:       slot.EndTime.Format("2006-01-02 15:04"),
				}
			}
		}
	}

	// Remove from old room index if room changed
	if existingSlot.RoomID != meetingSlot.RoomID {
		if r.meetingSlotsByRoomID[existingSlot.RoomID] != nil {
			delete(r.meetingSlotsByRoomID[existingSlot.RoomID], id)
		}
	}

	// Remove from old organizer index if organizer changed
	if existingSlot.OrganizerEmail != meetingSlot.OrganizerEmail {
		if r.meetingSlotsByOrganizer[existingSlot.OrganizerEmail] != nil {
			delete(r.meetingSlotsByOrganizer[existingSlot.OrganizerEmail], id)
		}
	}

	// Update timestamps
	meetingSlot.CreatedAt = existingSlot.CreatedAt
	meetingSlot.UpdatedAt = time.Now()

	// Update the meeting slot
	r.meetingSlots[id] = meetingSlot

	// Update room index
	if r.meetingSlotsByRoomID[meetingSlot.RoomID] == nil {
		r.meetingSlotsByRoomID[meetingSlot.RoomID] = make(map[string]*domain.MeetingSlot)
	}
	r.meetingSlotsByRoomID[meetingSlot.RoomID][id] = meetingSlot

	// Update organizer index
	if r.meetingSlotsByOrganizer[meetingSlot.OrganizerEmail] == nil {
		r.meetingSlotsByOrganizer[meetingSlot.OrganizerEmail] = make(map[string]*domain.MeetingSlot)
	}
	r.meetingSlotsByOrganizer[meetingSlot.OrganizerEmail][id] = meetingSlot

	// Remove old guests
	if oldGuests, exists := r.guestMeetingSlotsByMeetingSlotID[id]; exists {
		for guestEmail := range oldGuests {
			if r.meetingSlotsByGuestEmail[guestEmail] != nil {
				delete(r.meetingSlotsByGuestEmail[guestEmail], id)
			}
		}
	}

	// Add new guests
	now := time.Now()
	r.guestMeetingSlotsByMeetingSlotID[id] = make(map[string]*domain.GuestMeetingSlot)
	for _, guest := range guests {
		r.addGuestInternal(id, guest, now)
	}

	return nil
}

func (r *meetingSlotRepository) DeleteMeetingSlot(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	meetingSlot, exists := r.meetingSlots[id]
	if !exists {
		return domain.ErrMeetingSlotNotFound{MeetingSlotID: id}
	}

	// Remove from main storage
	delete(r.meetingSlots, id)

	// Remove from room index (only this specific meeting, not all meetings in room)
	if r.meetingSlotsByRoomID[meetingSlot.RoomID] != nil {
		delete(r.meetingSlotsByRoomID[meetingSlot.RoomID], id)
	}

	// Remove from organizer index
	if r.meetingSlotsByOrganizer[meetingSlot.OrganizerEmail] != nil {
		delete(r.meetingSlotsByOrganizer[meetingSlot.OrganizerEmail], id)
	}

	// Remove guest associations
	if guestSlots, exists := r.guestMeetingSlotsByMeetingSlotID[id]; exists {
		for guestEmail := range guestSlots {
			if r.meetingSlotsByGuestEmail[guestEmail] != nil {
				delete(r.meetingSlotsByGuestEmail[guestEmail], id)
			}
		}
		delete(r.guestMeetingSlotsByMeetingSlotID, id)
	}

	return nil
}

func (r *meetingSlotRepository) CancelMeetingSlot(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	meetingSlot, exists := r.meetingSlots[id]
	if !exists {
		return domain.ErrMeetingSlotNotFound{MeetingSlotID: id}
	}

	if meetingSlot.Status == domain.MeetingSlotStatusCancelled {
		return domain.ErrMeetingAlreadyCancelled{MeetingSlotID: id}
	}

	meetingSlot.Status = domain.MeetingSlotStatusCancelled
	meetingSlot.UpdatedAt = time.Now()

	return nil
}

func (r *meetingSlotRepository) GetMeetingSlot(ctx context.Context, id string) (*domain.MeetingSlot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	meetingSlot, exists := r.meetingSlots[id]
	if !exists {
		return nil, domain.ErrMeetingSlotNotFound{MeetingSlotID: id}
	}
	return meetingSlot, nil
}

func (r *meetingSlotRepository) GetMeetingSlotsByRoomID(ctx context.Context, roomID string) ([]*domain.MeetingSlot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	roomSlots, exists := r.meetingSlotsByRoomID[roomID]
	if !exists {
		return []*domain.MeetingSlot{}, nil
	}

	result := make([]*domain.MeetingSlot, 0, len(roomSlots))
	for _, slot := range roomSlots {
		if !slot.IsCancelled() {
			result = append(result, slot)
		}
	}
	return result, nil
}

func (r *meetingSlotRepository) GetMeetingSlotsByGuestEmail(ctx context.Context, guestEmail string) ([]*domain.MeetingSlot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	guestMeetingSlots, exists := r.meetingSlotsByGuestEmail[guestEmail]
	if !exists {
		return []*domain.MeetingSlot{}, nil
	}

	var meetingSlots []*domain.MeetingSlot
	for _, guestSlot := range guestMeetingSlots {
		if slot, ok := r.meetingSlots[guestSlot.MeetingSlotID]; ok && !slot.IsCancelled() {
			meetingSlots = append(meetingSlots, slot)
		}
	}
	return meetingSlots, nil
}

// GetMeetingSlotsByRoomIDAndDateRange returns all meetings in a room that OVERLAP with the given time range
func (r *meetingSlotRepository) GetMeetingSlotsByRoomIDAndDateRange(ctx context.Context, roomID string, startTime time.Time, endTime time.Time) ([]*domain.MeetingSlot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	roomSlots, exists := r.meetingSlotsByRoomID[roomID]
	if !exists {
		return []*domain.MeetingSlot{}, nil
	}

	var result []*domain.MeetingSlot
	for _, slot := range roomSlots {
		if slot.IsCancelled() {
			continue
		}
		// Check if meeting overlaps with query range
		if slot.IsOverlapping(startTime, endTime) {
			result = append(result, slot)
		}
	}
	return result, nil
}

// GetMeetingSlotsByGuestEmailAndDateRange returns all meetings for a guest that OVERLAP with the given time range
func (r *meetingSlotRepository) GetMeetingSlotsByGuestEmailAndDateRange(ctx context.Context, guestEmail string, startTime time.Time, endTime time.Time) ([]*domain.MeetingSlot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	guestMeetingSlots, exists := r.meetingSlotsByGuestEmail[guestEmail]
	if !exists {
		return []*domain.MeetingSlot{}, nil
	}

	var result []*domain.MeetingSlot
	for _, guestSlot := range guestMeetingSlots {
		slot, ok := r.meetingSlots[guestSlot.MeetingSlotID]
		if !ok || slot.IsCancelled() {
			continue
		}
		// Check if meeting overlaps with query range
		if slot.IsOverlapping(startTime, endTime) {
			result = append(result, slot)
		}
	}
	return result, nil
}

// GetMeetingSlotsByDateRange returns all meetings that OVERLAP with the given time range
func (r *meetingSlotRepository) GetMeetingSlotsByDateRange(ctx context.Context, startTime time.Time, endTime time.Time) ([]*domain.MeetingSlot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*domain.MeetingSlot
	for _, slot := range r.meetingSlots {
		if slot.IsCancelled() {
			continue
		}
		if slot.IsOverlapping(startTime, endTime) {
			result = append(result, slot)
		}
	}
	return result, nil
}

func (r *meetingSlotRepository) AddGuestToMeetingSlot(ctx context.Context, meetingSlotID string, guest *domain.Guest) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.meetingSlots[meetingSlotID]; !exists {
		return domain.ErrMeetingSlotNotFound{MeetingSlotID: meetingSlotID}
	}

	// Check if guest is already in the meeting
	if r.meetingSlotsByGuestEmail[guest.Email] != nil {
		if _, exists := r.meetingSlotsByGuestEmail[guest.Email][meetingSlotID]; exists {
			return domain.ErrGuestAlreadyInMeeting{GuestEmail: guest.Email, MeetingSlotID: meetingSlotID}
		}
	}

	// Initialize maps if needed
	if r.meetingSlotsByGuestEmail[guest.Email] == nil {
		r.meetingSlotsByGuestEmail[guest.Email] = make(map[string]*domain.GuestMeetingSlot)
	}
	if r.guestMeetingSlotsByMeetingSlotID[meetingSlotID] == nil {
		r.guestMeetingSlotsByMeetingSlotID[meetingSlotID] = make(map[string]*domain.GuestMeetingSlot)
	}

	r.addGuestInternal(meetingSlotID, guest, time.Now())
	return nil
}

func (r *meetingSlotRepository) RemoveGuestFromMeetingSlot(ctx context.Context, meetingSlotID string, guestEmail string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.meetingSlots[meetingSlotID]; !exists {
		return domain.ErrMeetingSlotNotFound{MeetingSlotID: meetingSlotID}
	}

	// Check if guest is in the meeting
	if r.meetingSlotsByGuestEmail[guestEmail] == nil {
		return domain.ErrGuestNotInMeeting{GuestEmail: guestEmail, MeetingSlotID: meetingSlotID}
	}
	if _, exists := r.meetingSlotsByGuestEmail[guestEmail][meetingSlotID]; !exists {
		return domain.ErrGuestNotInMeeting{GuestEmail: guestEmail, MeetingSlotID: meetingSlotID}
	}

	// Remove from both indices
	delete(r.meetingSlotsByGuestEmail[guestEmail], meetingSlotID)
	if r.guestMeetingSlotsByMeetingSlotID[meetingSlotID] != nil {
		delete(r.guestMeetingSlotsByMeetingSlotID[meetingSlotID], guestEmail)
	}

	return nil
}

func (r *meetingSlotRepository) GetGuestsByMeetingSlotID(ctx context.Context, meetingSlotID string) ([]*domain.GuestMeetingSlot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if _, exists := r.meetingSlots[meetingSlotID]; !exists {
		return nil, domain.ErrMeetingSlotNotFound{MeetingSlotID: meetingSlotID}
	}

	guestSlots, exists := r.guestMeetingSlotsByMeetingSlotID[meetingSlotID]
	if !exists {
		return []*domain.GuestMeetingSlot{}, nil
	}

	result := make([]*domain.GuestMeetingSlot, 0, len(guestSlots))
	for _, guestSlot := range guestSlots {
		result = append(result, guestSlot)
	}
	return result, nil
}

func (r *meetingSlotRepository) GetMeetingSlotsByOrganizer(ctx context.Context, organizerEmail string) ([]*domain.MeetingSlot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	organizerSlots, exists := r.meetingSlotsByOrganizer[organizerEmail]
	if !exists {
		return []*domain.MeetingSlot{}, nil
	}

	result := make([]*domain.MeetingSlot, 0, len(organizerSlots))
	for _, slot := range organizerSlots {
		if !slot.IsCancelled() {
			result = append(result, slot)
		}
	}
	return result, nil
}
