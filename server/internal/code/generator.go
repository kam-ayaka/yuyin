package code

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
)

const defaultAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func NewRoomCode(length int) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("invalid room code length")
	}

	var builder strings.Builder
	builder.Grow(length)

	for i := 0; i < length; i++ {
		index, err := rand.Int(rand.Reader, big.NewInt(int64(len(defaultAlphabet))))
		if err != nil {
			return "", err
		}

		builder.WriteByte(defaultAlphabet[index.Int64()])
	}

	return builder.String(), nil
}

func NewParticipantIdentity(prefix string) (string, error) {
	suffix, err := NewRoomCode(8)
	if err != nil {
		return "", err
	}

	return strings.ToLower(prefix) + "_" + strings.ToLower(suffix), nil
}
