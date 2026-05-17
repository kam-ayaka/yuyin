package service

import (
	"strings"
	"testing"

	"yuyin/server/internal/config"
	"yuyin/server/internal/models"
	"yuyin/server/internal/store/memory"
)

type fakeTokenIssuer struct{}

func (f fakeTokenIssuer) IssueJoinToken(
	roomName string,
	identity string,
	displayName string,
	roomAdmin bool,
) (IssuedToken, error) {
	return IssuedToken{
		Value: "test-token",
		Mode:  "stub",
	}, nil
}

func newTestRoomService() *RoomService {
	return NewRoomService(
		config.AppConfig{
			LiveKitWSURL:    "ws://127.0.0.1:7880",
			RoomCodeLength:  6,
			RoomTTLMinutes:  60,
			MaxParticipants: 2,
		},
		memory.NewRoomStore(),
		fakeTokenIssuer{},
	)
}

func TestRoomService_CreateRoom_Success(t *testing.T) {
	svc := newTestRoomService()

	resp, err := svc.CreateRoom(models.CreateRoomRequest{
		ClientID:    "host-001",
		DisplayName: "TestHost",
	})
	if err != nil {
		t.Fatalf("CreateRoom failed: %v", err)
	}

	if resp.RoomCode == "" {
		t.Error("room code should not be empty")
	}
	if len(resp.RoomCode) != 6 {
		t.Errorf("room code length = %d, want 6", len(resp.RoomCode))
	}
	if !resp.Participant.IsHost {
		t.Error("creator should be host")
	}
	if resp.Participant.DisplayName != "TestHost" {
		t.Errorf("display name = %q, want %q", resp.Participant.DisplayName, "TestHost")
	}
	if resp.TokenMode != "stub" {
		t.Errorf("token mode = %q, want %q", resp.TokenMode, "stub")
	}
}

func TestRoomService_CreateRoom_EmptyDisplayName(t *testing.T) {
	svc := newTestRoomService()

	_, err := svc.CreateRoom(models.CreateRoomRequest{
		ClientID:    "host-001",
		DisplayName: "",
	})
	if err != ErrInvalidDisplayName {
		t.Errorf("expected ErrInvalidDisplayName, got %v", err)
	}
}

func TestRoomService_CreateRoom_EmptyClientID(t *testing.T) {
	svc := newTestRoomService()

	_, err := svc.CreateRoom(models.CreateRoomRequest{
		ClientID:    "",
		DisplayName: "TestHost",
	})
	if err != ErrInvalidClientID {
		t.Errorf("expected ErrInvalidClientID, got %v", err)
	}
}

func TestRoomService_JoinRoom_Success(t *testing.T) {
	svc := newTestRoomService()

	createResp, err := svc.CreateRoom(models.CreateRoomRequest{
		ClientID:    "host-001",
		DisplayName: "Host",
	})
	if err != nil {
		t.Fatal(err)
	}

	resp, err := svc.JoinRoom(models.JoinRoomRequest{
		RoomCode:    createResp.RoomCode,
		ClientID:    "guest-001",
		DisplayName: "Guest",
	})
	if err != nil {
		t.Fatalf("JoinRoom failed: %v", err)
	}

	if resp.RoomCode != createResp.RoomCode {
		t.Errorf("room code = %q, want %q", resp.RoomCode, createResp.RoomCode)
	}
	if resp.ParticipantCount != 2 {
		t.Errorf("participant count = %d, want 2", resp.ParticipantCount)
	}
	if resp.Participant.IsHost {
		t.Error("guest should not be host")
	}
	if resp.Participant.DisplayName != "Guest" {
		t.Errorf("display name = %q, want %q", resp.Participant.DisplayName, "Guest")
	}
}

func TestRoomService_JoinRoom_NotFound(t *testing.T) {
	svc := newTestRoomService()

	_, err := svc.JoinRoom(models.JoinRoomRequest{
		RoomCode:    "XXXXXX",
		ClientID:    "guest-001",
		DisplayName: "Guest",
	})
	if err != ErrRoomNotFound {
		t.Errorf("expected ErrRoomNotFound, got %v", err)
	}
}

func TestRoomService_JoinRoom_Full(t *testing.T) {
	svc := newTestRoomService()

	createResp, err := svc.CreateRoom(models.CreateRoomRequest{
		ClientID:    "host-001",
		DisplayName: "Host",
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.JoinRoom(models.JoinRoomRequest{
		RoomCode:    createResp.RoomCode,
		ClientID:    "guest-001",
		DisplayName: "Guest1",
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.JoinRoom(models.JoinRoomRequest{
		RoomCode:    createResp.RoomCode,
		ClientID:    "guest-002",
		DisplayName: "Guest2",
	})
	if err != ErrRoomFull {
		t.Errorf("expected ErrRoomFull, got %v", err)
	}
}

func TestRoomService_JoinRoom_EmptyDisplayName(t *testing.T) {
	svc := newTestRoomService()

	_, err := svc.JoinRoom(models.JoinRoomRequest{
		RoomCode:    "XXXXXX",
		ClientID:    "guest-001",
		DisplayName: "",
	})
	if err != ErrInvalidDisplayName {
		t.Errorf("expected ErrInvalidDisplayName, got %v", err)
	}
}

func TestRoomService_JoinRoom_CaseInsensitiveCode(t *testing.T) {
	svc := newTestRoomService()

	createResp, err := svc.CreateRoom(models.CreateRoomRequest{
		ClientID:    "host-001",
		DisplayName: "Host",
	})
	if err != nil {
		t.Fatal(err)
	}

	lowerCode := strings.ToLower(createResp.RoomCode)
	resp, err := svc.JoinRoom(models.JoinRoomRequest{
		RoomCode:    lowerCode,
		ClientID:    "guest-001",
		DisplayName: "Guest",
	})
	if err != nil {
		t.Fatalf("JoinRoom with lowercase code failed: %v", err)
	}

	if resp.RoomCode != createResp.RoomCode {
		t.Errorf("room code = %q, want %q", resp.RoomCode, createResp.RoomCode)
	}
}

func TestRoomService_JoinRoom_RejoinUpdatesDisplayName(t *testing.T) {
	svc := newTestRoomService()

	createResp, err := svc.CreateRoom(models.CreateRoomRequest{
		ClientID:    "host-001",
		DisplayName: "Host",
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.JoinRoom(models.JoinRoomRequest{
		RoomCode:    createResp.RoomCode,
		ClientID:    "guest-001",
		DisplayName: "OldName",
	})
	if err != nil {
		t.Fatal(err)
	}

	resp, err := svc.JoinRoom(models.JoinRoomRequest{
		RoomCode:    createResp.RoomCode,
		ClientID:    "guest-001",
		DisplayName: "NewName",
	})
	if err != nil {
		t.Fatal(err)
	}

	if resp.Participant.DisplayName != "NewName" {
		t.Errorf("display name = %q, want %q", resp.Participant.DisplayName, "NewName")
	}
	if resp.ParticipantCount != 2 {
		t.Errorf("participant count = %d, want 2", resp.ParticipantCount)
	}
}

func TestRoomService_LeaveRoom_DeletesEmptyRoom(t *testing.T) {
	svc := newTestRoomService()

	createResp, err := svc.CreateRoom(models.CreateRoomRequest{
		ClientID:    "host-001",
		DisplayName: "Host",
	})
	if err != nil {
		t.Fatal(err)
	}

	err = svc.LeaveRoom(models.LeaveRoomRequest{
		RoomCode: createResp.RoomCode,
		ClientID: "host-001",
	})
	if err != nil {
		t.Fatalf("LeaveRoom failed: %v", err)
	}

	_, err = svc.JoinRoom(models.JoinRoomRequest{
		RoomCode:    createResp.RoomCode,
		ClientID:    "guest-001",
		DisplayName: "Guest",
	})
	if err != ErrRoomNotFound {
		t.Errorf("expected ErrRoomNotFound after last participant left, got %v", err)
	}
}

func TestRoomService_LeaveRoom_NotFoundIsNoop(t *testing.T) {
	svc := newTestRoomService()

	err := svc.LeaveRoom(models.LeaveRoomRequest{
		RoomCode: "XXXXXX",
		ClientID: "host-001",
	})
	if err != nil {
		t.Errorf("LeaveRoom on non-existent room should not error, got %v", err)
	}
}

func TestRoomService_LeaveRoom_RemovesOneParticipant(t *testing.T) {
	svc := newTestRoomService()

	createResp, err := svc.CreateRoom(models.CreateRoomRequest{
		ClientID:    "host-001",
		DisplayName: "Host",
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.JoinRoom(models.JoinRoomRequest{
		RoomCode:    createResp.RoomCode,
		ClientID:    "guest-001",
		DisplayName: "Guest",
	})
	if err != nil {
		t.Fatal(err)
	}

	err = svc.LeaveRoom(models.LeaveRoomRequest{
		RoomCode: createResp.RoomCode,
		ClientID: "guest-001",
	})
	if err != nil {
		t.Fatalf("LeaveRoom failed: %v", err)
	}

	resp, err := svc.JoinRoom(models.JoinRoomRequest{
		RoomCode:    createResp.RoomCode,
		ClientID:    "guest-002",
		DisplayName: "Guest2",
	})
	if err != nil {
		t.Fatal(err)
	}

	if resp.ParticipantCount != 2 {
		t.Errorf("participant count = %d, want 2", resp.ParticipantCount)
	}
}

func TestRoomService_CloseRoom_RejectsNonHost(t *testing.T) {
	svc := newTestRoomService()

	createResp, err := svc.CreateRoom(models.CreateRoomRequest{
		ClientID:    "host-001",
		DisplayName: "Host",
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.JoinRoom(models.JoinRoomRequest{
		RoomCode:    createResp.RoomCode,
		ClientID:    "guest-001",
		DisplayName: "Guest",
	})
	if err != nil {
		t.Fatal(err)
	}

	err = svc.CloseRoom(models.CloseRoomRequest{
		RoomCode: createResp.RoomCode,
		ClientID: "guest-001",
	})
	if err != ErrForbidden {
		t.Errorf("expected ErrForbidden, got %v", err)
	}
}

func TestRoomService_CloseRoom_AllowsHost(t *testing.T) {
	svc := newTestRoomService()

	createResp, err := svc.CreateRoom(models.CreateRoomRequest{
		ClientID:    "host-001",
		DisplayName: "Host",
	})
	if err != nil {
		t.Fatal(err)
	}

	err = svc.CloseRoom(models.CloseRoomRequest{
		RoomCode: createResp.RoomCode,
		ClientID: "host-001",
	})
	if err != nil {
		t.Fatalf("CloseRoom failed: %v", err)
	}

	_, err = svc.JoinRoom(models.JoinRoomRequest{
		RoomCode:    createResp.RoomCode,
		ClientID:    "guest-001",
		DisplayName: "Guest",
	})
	if err != ErrRoomClosed {
		t.Errorf("expected ErrRoomClosed after close, got %v", err)
	}
}

func TestRoomService_CloseRoom_NotFound(t *testing.T) {
	svc := newTestRoomService()

	err := svc.CloseRoom(models.CloseRoomRequest{
		RoomCode: "XXXXXX",
		ClientID: "host-001",
	})
	if err != ErrRoomNotFound {
		t.Errorf("expected ErrRoomNotFound, got %v", err)
	}
}

func TestRoomService_ListParticipants_Success(t *testing.T) {
	svc := newTestRoomService()

	createResp, err := svc.CreateRoom(models.CreateRoomRequest{
		ClientID:    "host-001",
		DisplayName: "Host",
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.JoinRoom(models.JoinRoomRequest{
		RoomCode:    createResp.RoomCode,
		ClientID:    "guest-001",
		DisplayName: "Guest",
	})
	if err != nil {
		t.Fatal(err)
	}

	participants, err := svc.ListParticipants(createResp.RoomCode)
	if err != nil {
		t.Fatalf("ListParticipants failed: %v", err)
	}

	if len(participants) != 2 {
		t.Errorf("participant count = %d, want 2", len(participants))
	}
}

func TestRoomService_ListParticipants_NotFound(t *testing.T) {
	svc := newTestRoomService()

	_, err := svc.ListParticipants("XXXXXX")
	if err != ErrRoomNotFound {
		t.Errorf("expected ErrRoomNotFound, got %v", err)
	}
}
