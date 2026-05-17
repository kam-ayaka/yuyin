package config

import (
	"fmt"
	"os"
)

type AppConfig struct {
	Port               string
	AllowOrigin        string
	PublicBaseURL      string
	LiveKitWSURL       string
	LiveKitAPIKey      string
	LiveKitAPISecret   string
	RoomCodeLength     int
	RoomTTLMinutes     int
	MaxParticipants    int
	AllowFakeTokens    bool
}

func Load() AppConfig {
	return AppConfig{
		Port:             getEnv("PORT", "3000"),
		AllowOrigin:      getEnv("ALLOW_ORIGIN", "*"),
		PublicBaseURL:    getEnv("PUBLIC_BASE_URL", "http://127.0.0.1:3000"),
		LiveKitWSURL:     getEnv("LIVEKIT_WS_URL", "ws://127.0.0.1:7880"),
		LiveKitAPIKey:    getEnv("LIVEKIT_API_KEY", ""),
		LiveKitAPISecret: getEnv("LIVEKIT_API_SECRET", ""),
		RoomCodeLength:   getEnvAsInt("ROOM_CODE_LENGTH", 6),
		RoomTTLMinutes:   getEnvAsInt("ROOM_TTL_MINUTES", 360),
		MaxParticipants:  getEnvAsInt("ROOM_MAX_PARTICIPANTS", 8),
		AllowFakeTokens:  getEnvAsBool("ALLOW_FAKE_TOKENS", true),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func getEnvAsInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	var parsed int
	_, err := fmtSscanf(value, &parsed)
	if err != nil {
		return fallback
	}

	return parsed
}

func getEnvAsBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	switch value {
	case "1", "true", "TRUE", "True", "yes", "YES":
		return true
	case "0", "false", "FALSE", "False", "no", "NO":
		return false
	default:
		return fallback
	}
}

func (c AppConfig) Validate() error {
	if c.RoomCodeLength < 4 || c.RoomCodeLength > 12 {
		return fmt.Errorf("ROOM_CODE_LENGTH must be between 4 and 12")
	}
	if c.RoomTTLMinutes < 1 {
		return fmt.Errorf("ROOM_TTL_MINUTES must be positive")
	}
	if c.MaxParticipants < 1 && c.MaxParticipants != 0 {
		return fmt.Errorf("ROOM_MAX_PARTICIPANTS must be positive or 0 for unlimited")
	}
	if c.LiveKitWSURL == "" {
		return fmt.Errorf("LIVEKIT_WS_URL is required")
	}
	if c.Port == "" {
		return fmt.Errorf("PORT is required")
	}
	return nil
}

func fmtSscanf(value string, parsed *int) (int, error) {
	return fmt.Sscanf(value, "%d", parsed)
}
