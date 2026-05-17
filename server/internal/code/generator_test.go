package code

import (
	"strings"
	"testing"
)

func TestNewRoomCode_Length(t *testing.T) {
	for _, length := range []int{4, 6, 8, 12} {
		code, err := NewRoomCode(length)
		if err != nil {
			t.Fatalf("NewRoomCode(%d) returned error: %v", length, err)
		}
		if len(code) != length {
			t.Errorf("NewRoomCode(%d) length = %d, want %d", length, len(code), length)
		}
	}
}

func TestNewRoomCode_InvalidLength(t *testing.T) {
	_, err := NewRoomCode(0)
	if err == nil {
		t.Error("NewRoomCode(0) should return error")
	}

	_, err = NewRoomCode(-1)
	if err == nil {
		t.Error("NewRoomCode(-1) should return error")
	}
}

func TestNewRoomCode_Alphabet(t *testing.T) {
	for i := 0; i < 100; i++ {
		code, err := NewRoomCode(6)
		if err != nil {
			t.Fatal(err)
		}

		for _, ch := range code {
			if !strings.ContainsRune(defaultAlphabet, ch) {
				t.Errorf("NewRoomCode generated invalid character: %c (code: %s)", ch, code)
			}
		}
	}
}

func TestNewRoomCode_NoConfusableChars(t *testing.T) {
	confusable := "0O1I"
	for i := 0; i < 50; i++ {
		code, err := NewRoomCode(6)
		if err != nil {
			t.Fatal(err)
		}

		if strings.ContainsAny(code, confusable) {
			t.Errorf("NewRoomCode contains confusable character: %s", code)
		}
	}
}

func TestNewRoomCode_Uniqueness(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 200; i++ {
		code, err := NewRoomCode(6)
		if err != nil {
			t.Fatal(err)
		}
		if seen[code] {
			t.Errorf("duplicate room code generated: %s", code)
		}
		seen[code] = true
	}
}

func TestNewParticipantIdentity_Format(t *testing.T) {
	for _, prefix := range []string{"host", "guest"} {
		identity, err := NewParticipantIdentity(prefix)
		if err != nil {
			t.Fatal(err)
		}

		if !strings.HasPrefix(identity, strings.ToLower(prefix)+"_") {
			t.Errorf("NewParticipantIdentity(%q) = %q, want prefix %q_", prefix, identity, strings.ToLower(prefix))
		}
	}
}
