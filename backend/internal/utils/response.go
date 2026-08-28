package utils

import "github.com/gofiber/fiber/v2"

// Format response API yang konsisten di seluruh aplikasi. Pesan error tidak
// pernah membocorkan detail internal (nama tabel, query SQL, stack trace,
// path filesystem) ke client — hanya pesan yang aman ditampilkan ke user.
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}

func Success(c *fiber.Ctx, status int, message string, data interface{}) error {
	return c.Status(status).JSON(APIResponse{Success: true, Message: message, Data: data})
}

func SuccessWithMeta(c *fiber.Ctx, status int, message string, data interface{}, meta interface{}) error {
	return c.Status(status).JSON(APIResponse{Success: true, Message: message, Data: data, Meta: meta})
}

func Error(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(APIResponse{Success: false, Message: message})
}
