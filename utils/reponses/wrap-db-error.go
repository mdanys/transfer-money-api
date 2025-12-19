package utils

import (
	"errors"
	"strings"

	"github.com/lib/pq"
	"gorm.io/gorm"
)

type AppError struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

func WrapDBError(err error) *AppError {
	if err == nil {
		return nil
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &AppError{
			Message: "Record not found",
			Code:    "NOT_FOUND",
		}
	}

	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case "23505":
			return &AppError{
				Message: parsePGDetail(pqErr.Detail),
				Code:    "DUPLICATE",
			}
		default:
			return &AppError{
				Message: "Database error: " + pqErr.Message,
				Code:    string(pqErr.Code),
			}
		}
	}

	return &AppError{
		Message: err.Error(),
		Code:    "DB_ERROR",
	}
}

func parsePGDetail(detail string) string {
	if detail == "" {
		return "Database constraint violation"
	}
	return strings.TrimSuffix(detail, ".")
}
