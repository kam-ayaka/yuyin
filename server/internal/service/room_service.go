package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"yuyin/server/internal/code"
	"yuyin/server/internal/config"
	"yuyin/server/internal/models"
)

// RoomService 是整个后端的核心业务层。
// DeepSeek 接力时优先补测试，再决定是否扩展额外能力。
// 当前文件已经覆盖了 MVP 的主要流程，后续可继续补：
// 1. 过期房间清理
// 2. 房间成员列表读取
// 3. 更细的输入校验
// 4. 更完整的重复加入处理

var (
	ErrInvalidDisplayName = errors.New("display name is required")
	ErrInvalidClientID    = errors.New("client id is required")
	ErrRoomNotFound       = errors.New("room does not exist")
	ErrRoomClosed         = errors.New("room is closed")
	ErrRoomFull           = errors.New("room is full")
	ErrForbidden          = errors.New("forbidden")
)

type RoomService struct {
	cfg         config.AppConfig
	store       Store
	tokenIssuer TokenIssuer
}

func NewRoomService(
	cfg config.AppConfig,
	store Store,
	tokenIssuer TokenIssuer,
) *RoomService {
	return &RoomService{
		cfg:         cfg,
		store:       store,
		tokenIssuer: tokenIssuer,
	}
}

func (s *RoomService) CreateRoom(
	req models.CreateRoomRequest,
) (*models.CreateRoomResponse, error) {
	if strings.TrimSpace(req.DisplayName) == "" {
		return nil, ErrInvalidDisplayName
	}

	if strings.TrimSpace(req.ClientID) == "" {
		return nil, ErrInvalidClientID
	}

	now := time.Now().UTC()
	roomCode, err := s.generateUniqueRoomCode()
	if err != nil {
		return nil, err
	}

	identity, err := code.NewParticipantIdentity("host")
	if err != nil {
		return nil, err
	}

	host := models.Participant{
		ClientID:    req.ClientID,
		Identity:    identity,
		DisplayName: strings.TrimSpace(req.DisplayName),
		IsHost:      true,
		JoinedAt:    now,
	}

	room := &models.Room{
		Code:            roomCode,
		LiveKitRoomName: "room_" + roomCode,
		HostClientID:    req.ClientID,
		Status:          models.RoomStatusOpen,
		MaxParticipants: s.cfg.MaxParticipants,
		Participants:    []models.Participant{host},
		CreatedAt:       now,
		UpdatedAt:       now,
		ExpiresAt:       now.Add(time.Duration(s.cfg.RoomTTLMinutes) * time.Minute),
	}

	if err := s.store.Save(room); err != nil {
		return nil, err
	}

	token, err := s.tokenIssuer.IssueJoinToken(
		room.LiveKitRoomName,
		host.Identity,
		host.DisplayName,
		true,
	)
	if err != nil {
		return nil, err
	}

	return &models.CreateRoomResponse{
		RoomCode:    room.Code,
		RoomName:    room.LiveKitRoomName,
		WsURL:       s.cfg.LiveKitWSURL,
		Token:       token.Value,
		TokenMode:   token.Mode,
		ExpiresAt:   room.ExpiresAt,
		Participant: host,
	}, nil
}

func (s *RoomService) JoinRoom(
	req models.JoinRoomRequest,
) (*models.JoinRoomResponse, error) {
	if strings.TrimSpace(req.DisplayName) == "" {
		return nil, ErrInvalidDisplayName
	}

	if strings.TrimSpace(req.ClientID) == "" {
		return nil, ErrInvalidClientID
	}

	roomCode := strings.ToUpper(strings.TrimSpace(req.RoomCode))
	room, found, err := s.store.Get(roomCode)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrRoomNotFound
	}
	if room.Status != models.RoomStatusOpen {
		return nil, ErrRoomClosed
	}
	if room.ExpiresAt.Before(time.Now().UTC()) {
		return nil, ErrRoomClosed
	}

	existingIndex := findParticipantIndex(room.Participants, req.ClientID)
	var participant models.Participant

	if existingIndex >= 0 {
		participant = room.Participants[existingIndex]
		participant.DisplayName = strings.TrimSpace(req.DisplayName)
		room.Participants[existingIndex] = participant
	} else {
		if room.MaxParticipants > 0 && len(room.Participants) >= room.MaxParticipants {
			return nil, ErrRoomFull
		}

		identity, err := code.NewParticipantIdentity("guest")
		if err != nil {
			return nil, err
		}

		participant = models.Participant{
			ClientID:    req.ClientID,
			Identity:    identity,
			DisplayName: strings.TrimSpace(req.DisplayName),
			IsHost:      false,
			JoinedAt:    time.Now().UTC(),
		}

		room.Participants = append(room.Participants, participant)
	}

	room.UpdatedAt = time.Now().UTC()
	if err := s.store.Save(room); err != nil {
		return nil, err
	}

	token, err := s.tokenIssuer.IssueJoinToken(
		room.LiveKitRoomName,
		participant.Identity,
		participant.DisplayName,
		false,
	)
	if err != nil {
		return nil, err
	}

	return &models.JoinRoomResponse{
		RoomCode:         room.Code,
		RoomName:         room.LiveKitRoomName,
		WsURL:            s.cfg.LiveKitWSURL,
		Token:            token.Value,
		TokenMode:        token.Mode,
		Participant:      participant,
		ParticipantCount: len(room.Participants),
	}, nil
}

func (s *RoomService) LeaveRoom(req models.LeaveRoomRequest) error {
	roomCode := strings.ToUpper(strings.TrimSpace(req.RoomCode))
	room, found, err := s.store.Get(roomCode)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}

	index := findParticipantIndex(room.Participants, req.ClientID)
	if index < 0 {
		return nil
	}

	room.Participants = append(room.Participants[:index], room.Participants[index+1:]...)
	room.UpdatedAt = time.Now().UTC()

	if len(room.Participants) == 0 {
		return s.store.Delete(room.Code)
	}

	return s.store.Save(room)
}

func (s *RoomService) CloseRoom(req models.CloseRoomRequest) error {
	roomCode := strings.ToUpper(strings.TrimSpace(req.RoomCode))
	room, found, err := s.store.Get(roomCode)
	if err != nil {
		return err
	}
	if !found {
		return ErrRoomNotFound
	}
	if room.HostClientID != req.ClientID {
		return ErrForbidden
	}

	room.Status = models.RoomStatusClosed
	return s.store.Save(room)
}

func (s *RoomService) ListParticipants(roomCode string) ([]models.Participant, error) {
	code := strings.ToUpper(strings.TrimSpace(roomCode))
	room, found, err := s.store.Get(code)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrRoomNotFound
	}

	result := make([]models.Participant, len(room.Participants))
	copy(result, room.Participants)
	return result, nil
}

func (s *RoomService) CleanupExpiredRooms() {
	for {
		time.Sleep(1 * time.Minute)

		rooms, err := s.store.List()
		if err != nil {
			continue
		}

		now := time.Now().UTC()
		for _, room := range rooms {
			if room.ExpiresAt.Before(now) || room.Status == models.RoomStatusClosed {
				_ = s.store.Delete(room.Code)
			}
		}
	}
}

func (s *RoomService) generateUniqueRoomCode() (string, error) {
	for i := 0; i < 12; i++ {
		codeValue, err := code.NewRoomCode(s.cfg.RoomCodeLength)
		if err != nil {
			return "", err
		}

		_, found, err := s.store.Get(codeValue)
		if err != nil {
			return "", err
		}
		if !found {
			return codeValue, nil
		}
	}

	return "", fmt.Errorf("failed to generate unique room code")
}

func findParticipantIndex(participants []models.Participant, clientID string) int {
	for index, participant := range participants {
		if participant.ClientID == clientID {
			return index
		}
	}

	return -1
}
