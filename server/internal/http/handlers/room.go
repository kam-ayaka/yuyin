package handlers

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"yuyin/server/internal/models"
	"yuyin/server/internal/service"
)

type RoomHandler struct {
	roomService *service.RoomService
}

func NewRoomHandler(roomService *service.RoomService) *RoomHandler {
	return &RoomHandler{roomService: roomService}
}

func (h *RoomHandler) Create(c *fiber.Ctx) error {
	var req models.CreateRoomRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, fiber.StatusBadRequest, "BAD_REQUEST", "invalid request body")
	}

	resp, err := h.roomService.CreateRoom(req)
	if err != nil {
		return mapServiceError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(resp)
}

func (h *RoomHandler) Join(c *fiber.Ctx) error {
	var req models.JoinRoomRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, fiber.StatusBadRequest, "BAD_REQUEST", "invalid request body")
	}

	resp, err := h.roomService.JoinRoom(req)
	if err != nil {
		return mapServiceError(c, err)
	}

	return c.JSON(resp)
}

func (h *RoomHandler) Leave(c *fiber.Ctx) error {
	var req models.LeaveRoomRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, fiber.StatusBadRequest, "BAD_REQUEST", "invalid request body")
	}

	if err := h.roomService.LeaveRoom(req); err != nil {
		return mapServiceError(c, err)
	}

	return c.JSON(fiber.Map{"ok": true})
}

func (h *RoomHandler) Close(c *fiber.Ctx) error {
	var req models.CloseRoomRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, fiber.StatusBadRequest, "BAD_REQUEST", "invalid request body")
	}

	if err := h.roomService.CloseRoom(req); err != nil {
		return mapServiceError(c, err)
	}

	return c.JSON(fiber.Map{"ok": true})
}

func mapServiceError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrInvalidDisplayName):
		return writeError(c, fiber.StatusBadRequest, "INVALID_DISPLAY_NAME", err.Error())
	case errors.Is(err, service.ErrInvalidClientID):
		return writeError(c, fiber.StatusBadRequest, "INVALID_CLIENT_ID", err.Error())
	case errors.Is(err, service.ErrRoomNotFound):
		return writeError(c, fiber.StatusNotFound, "ROOM_NOT_FOUND", err.Error())
	case errors.Is(err, service.ErrRoomClosed):
		return writeError(c, fiber.StatusConflict, "ROOM_CLOSED", err.Error())
	case errors.Is(err, service.ErrRoomFull):
		return writeError(c, fiber.StatusConflict, "ROOM_FULL", err.Error())
	case errors.Is(err, service.ErrForbidden):
		return writeError(c, fiber.StatusForbidden, "FORBIDDEN", err.Error())
	default:
		return writeError(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
}

func writeError(c *fiber.Ctx, status int, code string, message string) error {
	return c.Status(status).JSON(fiber.Map{
		"error": fiber.Map{
			"code":    code,
			"message": message,
		},
	})
}
