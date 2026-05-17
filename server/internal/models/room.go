package models

import "time"

type RoomStatus string

const (
	RoomStatusOpen   RoomStatus = "open"
	RoomStatusClosed RoomStatus = "closed"
)

type Participant struct {
	ClientID    string    `json:"clientId"`
	Identity    string    `json:"identity"`
	DisplayName string    `json:"displayName"`
	IsHost      bool      `json:"isHost"`
	JoinedAt    time.Time `json:"joinedAt"`
}

type Room struct {
	Code             string        `json:"code"`
	LiveKitRoomName  string        `json:"liveKitRoomName"`
	HostClientID     string        `json:"hostClientId"`
	Status           RoomStatus    `json:"status"`
	MaxParticipants  int           `json:"maxParticipants"`
	Participants     []Participant `json:"participants"`
	CreatedAt        time.Time     `json:"createdAt"`
	UpdatedAt        time.Time     `json:"updatedAt"`
	ExpiresAt        time.Time     `json:"expiresAt"`
}

type CreateRoomRequest struct {
	ClientID    string `json:"clientId"`
	DisplayName string `json:"displayName"`
}

type JoinRoomRequest struct {
	RoomCode    string `json:"roomCode"`
	ClientID    string `json:"clientId"`
	DisplayName string `json:"displayName"`
}

type LeaveRoomRequest struct {
	RoomCode string `json:"roomCode"`
	ClientID string `json:"clientId"`
}

type CloseRoomRequest struct {
	RoomCode string `json:"roomCode"`
	ClientID string `json:"clientId"`
}

type CreateRoomResponse struct {
	RoomCode         string      `json:"roomCode"`
	RoomName         string      `json:"roomName"`
	WsURL            string      `json:"wsUrl"`
	Token            string      `json:"token"`
	TokenMode        string      `json:"tokenMode"`
	ExpiresAt        time.Time   `json:"expiresAt"`
	Participant      Participant `json:"participant"`
}

type JoinRoomResponse struct {
	RoomCode         string      `json:"roomCode"`
	RoomName         string      `json:"roomName"`
	WsURL            string      `json:"wsUrl"`
	Token            string      `json:"token"`
	TokenMode        string      `json:"tokenMode"`
	Participant      Participant `json:"participant"`
	ParticipantCount int         `json:"participantCount"`
}
