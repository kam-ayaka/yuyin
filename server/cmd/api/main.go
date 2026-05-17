package main

import (
	"log"

	"yuyin/server/internal/config"
	"yuyin/server/internal/http"
	"yuyin/server/internal/livekit"
	"yuyin/server/internal/service"
	"yuyin/server/internal/store/memory"
)

func main() {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("invalid config: %v", err)
	}

	store := memory.NewRoomStore()
	tokenIssuer := livekit.NewTokenProvider(
		cfg.LiveKitAPIKey,
		cfg.LiveKitAPISecret,
		cfg.AllowFakeTokens,
	)
	roomService := service.NewRoomService(cfg, store, tokenIssuer)

	go roomService.CleanupExpiredRooms()

	app := http.NewApp(cfg, roomService)

	log.Printf("yuyin api listening on :%s", cfg.Port)
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
