package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"yuyin/server/internal/config"
	"yuyin/server/internal/http/handlers"
	"yuyin/server/internal/service"
)

func NewApp(cfg config.AppConfig, roomService *service.RoomService) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName: "yuyin-api",
	})

	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.AllowOrigin,
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	healthHandler := handlers.NewHealthHandler()
	roomHandler := handlers.NewRoomHandler(roomService)

	api := app.Group("/api")
	api.Get("/health", healthHandler.Get)
	api.Post("/rooms", roomHandler.Create)
	api.Post("/rooms/join", roomHandler.Join)
	api.Post("/rooms/leave", roomHandler.Leave)
	api.Post("/rooms/close", roomHandler.Close)

	return app
}
