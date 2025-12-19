package utils

import (
	"log"

	"github.com/gofiber/fiber/v2"
)

type Response struct {
	Code    int    `json:"code"`
	Status  string `json:"status,omitempty"`
	Result  any    `json:"result,omitempty"`
	Message string `json:"message,omitempty"`
}

func Success(ctx *fiber.Ctx, data any) error {
	return ctx.Status(fiber.StatusOK).JSON(Response{
		Code:   fiber.StatusOK,
		Status: "SUCCESS",
		Result: data,
	})
}

func Error(ctx *fiber.Ctx, status int, message string, err any) error {
	if status >= 500 {
		log.Printf("[ERROR] %s - %v", message, err)
	}
	return ctx.Status(status).JSON(Response{
		Code:    status,
		Status:  "ERROR",
		Message: message,
	})
}

func BadRequest(ctx *fiber.Ctx, message string, err any) error {
	return Error(ctx, fiber.StatusBadRequest, message, err)
}

func NotFound(ctx *fiber.Ctx, message string) error {
	return Error(ctx, fiber.StatusNotFound, message, nil)
}

func InternalServerError(ctx *fiber.Ctx, err any) error {
	return Error(ctx, fiber.StatusInternalServerError, "Internal Server Error", err)
}