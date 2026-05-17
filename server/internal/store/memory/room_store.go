package memory

import (
	"sync"

	"yuyin/server/internal/models"
)

type RoomStore struct {
	mu    sync.RWMutex
	rooms map[string]*models.Room
}

func NewRoomStore() *RoomStore {
	return &RoomStore{
		rooms: map[string]*models.Room{},
	}
}

func (s *RoomStore) Save(room *models.Room) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.rooms[room.Code] = cloneRoom(room)
	return nil
}

func (s *RoomStore) Get(code string) (*models.Room, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	room, found := s.rooms[code]
	if !found {
		return nil, false, nil
	}

	return cloneRoom(room), true, nil
}

func (s *RoomStore) Delete(code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.rooms, code)
	return nil
}

func (s *RoomStore) List() ([]*models.Room, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*models.Room, 0, len(s.rooms))
	for _, room := range s.rooms {
		result = append(result, cloneRoom(room))
	}

	return result, nil
}

func cloneRoom(room *models.Room) *models.Room {
	if room == nil {
		return nil
	}

	participants := make([]models.Participant, len(room.Participants))
	copy(participants, room.Participants)

	return &models.Room{
		Code:            room.Code,
		LiveKitRoomName: room.LiveKitRoomName,
		HostClientID:    room.HostClientID,
		Status:          room.Status,
		MaxParticipants: room.MaxParticipants,
		Participants:    participants,
		CreatedAt:       room.CreatedAt,
		UpdatedAt:       room.UpdatedAt,
		ExpiresAt:       room.ExpiresAt,
	}
}
