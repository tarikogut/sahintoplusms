package response

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type Response struct {
	Success    bool        `json:"success"`
	Message    string      `json:"message,omitempty"`
	Data       interface{} `json:"data,omitempty"`
	Error      string      `json:"error,omitempty"`
	StatusCode int         `json:"status_code"`
}

type PaginatedResponse struct {
	Success    bool        `json:"success"`
	Data       interface{} `json:"data"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PerPage    int         `json:"per_page"`
	TotalPages int         `json:"total_pages"`
}

func Success(c *fiber.Ctx, data interface{}) error {
	return c.Status(http.StatusOK).JSON(Response{
		Success:    true,
		Data:       data,
		StatusCode: http.StatusOK,
	})
}

func SuccessWithMessage(c *fiber.Ctx, message string, data interface{}) error {
	return c.Status(http.StatusOK).JSON(Response{
		Success:    true,
		Message:    message,
		Data:       data,
		StatusCode: http.StatusOK,
	})
}

func OK(c *fiber.Ctx, message string, data interface{}) error {
	return c.Status(http.StatusOK).JSON(Response{
		Success:    true,
		Message:    message,
		Data:       data,
		StatusCode: http.StatusOK,
	})
}

func Created(c *fiber.Ctx, data interface{}) error {
	return c.Status(http.StatusCreated).JSON(Response{
		Success:    true,
		Data:       data,
		StatusCode: http.StatusCreated,
	})
}

func CreatedWithMessage(c *fiber.Ctx, message string, data interface{}) error {
	return c.Status(http.StatusCreated).JSON(Response{
		Success:    true,
		Message:    message,
		Data:       data,
		StatusCode: http.StatusCreated,
	})
}

func Error(c *fiber.Ctx, statusCode int, message string) error {
	return c.Status(statusCode).JSON(Response{
		Success:    false,
		Error:      message,
		StatusCode: statusCode,
	})
}

func BadRequest(c *fiber.Ctx, message string) error {
	return c.Status(http.StatusBadRequest).JSON(Response{
		Success:    false,
		Error:      message,
		StatusCode: http.StatusBadRequest,
	})
}

func Unauthorized(c *fiber.Ctx, message string) error {
	return c.Status(http.StatusUnauthorized).JSON(Response{
		Success:    false,
		Error:      message,
		StatusCode: http.StatusUnauthorized,
	})
}

func Forbidden(c *fiber.Ctx, message string) error {
	return c.Status(http.StatusForbidden).JSON(Response{
		Success:    false,
		Error:      message,
		StatusCode: http.StatusForbidden,
	})
}

func NotFound(c *fiber.Ctx, message string) error {
	return c.Status(http.StatusNotFound).JSON(Response{
		Success:    false,
		Error:      message,
		StatusCode: http.StatusNotFound,
	})
}

func Conflict(c *fiber.Ctx, message string) error {
	return c.Status(http.StatusConflict).JSON(Response{
		Success:    false,
		Error:      message,
		StatusCode: http.StatusConflict,
	})
}

func InternalError(c *fiber.Ctx, message string) error {
	return c.Status(http.StatusInternalServerError).JSON(Response{
		Success:    false,
		Error:      message,
		StatusCode: http.StatusInternalServerError,
	})
}

func InternalServerError(c *fiber.Ctx, message string) error {
	return InternalError(c, message)
}

func TooManyRequests(c *fiber.Ctx, message string) error {
	return c.Status(http.StatusTooManyRequests).JSON(Response{
		Success:    false,
		Error:      message,
		StatusCode: http.StatusTooManyRequests,
	})
}

func Paginated(c *fiber.Ctx, data interface{}, total int64, page, perPage int) error {
	totalPages := int(total) / perPage
	if int(total)%perPage > 0 {
		totalPages++
	}

	return c.Status(http.StatusOK).JSON(PaginatedResponse{
		Success:    true,
		Data:       data,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	})
}
