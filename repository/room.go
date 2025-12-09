package repository

import (
	"context"
	"meetingRoomReservation/domain"
	"sync"
)

type RoomRepository interface {
	CreateRoom(ctx context.Context, room *domain.Room) error
	GetRoom(ctx context.Context, id string) (*domain.Room, error)
	UpdateRoom(ctx context.Context, id string, room *domain.Room) error
	DeleteRoom(ctx context.Context, id string) error

	GetAllRooms(ctx context.Context) ([]*domain.Room, error)
	GetRoomsByCapacityAndStatus(ctx context.Context, capacity int, status domain.RoomStatus) ([]*domain.Room, error)
	UpdateRoomStatus(ctx context.Context, id string, status domain.RoomStatus) error
}

type roomRepository struct {
	rooms map[string]*domain.Room
	mu    sync.RWMutex
}

func NewRoomRepository() RoomRepository {
	return &roomRepository{rooms: make(map[string]*domain.Room), mu: sync.RWMutex{}}
}

func (r *roomRepository) CreateRoom(ctx context.Context, room *domain.Room) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.rooms[room.ID]; exists {
		return domain.ErrRoomAlreadyExists{RoomID: room.ID}
	}
	r.rooms[room.ID] = room
	return nil
}

func (r *roomRepository) GetRoom(ctx context.Context, id string) (*domain.Room, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	room, exists := r.rooms[id]
	if !exists {
		return nil, domain.ErrRoomNotFound{RoomID: id}
	}
	return room, nil
}

func (r *roomRepository) UpdateRoom(ctx context.Context, id string, room *domain.Room) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.rooms[id]; !exists {
		return domain.ErrRoomNotFound{RoomID: id}
	}
	r.rooms[id] = room
	return nil
}

func (r *roomRepository) DeleteRoom(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.rooms[id]; !exists {
		return domain.ErrRoomNotFound{RoomID: id}
	}
	delete(r.rooms, id)
	return nil
}

func (r *roomRepository) GetAllRooms(ctx context.Context) ([]*domain.Room, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rooms := make([]*domain.Room, 0, len(r.rooms))
	for _, room := range r.rooms {
		rooms = append(rooms, room)
	}
	return rooms, nil
}

func (r *roomRepository) GetRoomsByCapacityAndStatus(ctx context.Context, capacity int, status domain.RoomStatus) ([]*domain.Room, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var rooms []*domain.Room
	for _, room := range r.rooms {
		if room.Capacity >= capacity && room.Status == status {
			rooms = append(rooms, room)
		}
	}
	return rooms, nil
}

func (r *roomRepository) UpdateRoomStatus(ctx context.Context, id string, status domain.RoomStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	room, exists := r.rooms[id]
	if !exists {
		return domain.ErrRoomNotFound{RoomID: id}
	}
	room.Status = status
	return nil
}
