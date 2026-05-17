package service

import "yuyin/server/internal/models"

type Store interface {
	Save(room *models.Room) error
	Get(code string) (*models.Room, bool, error)
	Delete(code string) error
	List() ([]*models.Room, error)
}

type IssuedToken struct {
	Value string
	Mode  string
}

type TokenIssuer interface {
	IssueJoinToken(roomName, identity, displayName string, roomAdmin bool) (IssuedToken, error)
}
