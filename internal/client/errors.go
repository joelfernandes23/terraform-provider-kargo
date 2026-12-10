package client

import (
	"errors"
	"fmt"
	"net/http"
)

// APIError describes a failed Kargo API request.
type APIError struct {
	HTTPStatus int
	Code       string
	Method     string
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s returned %s (HTTP %d): %s", e.Method, e.Code, e.HTTPStatus, e.Message)
}

// errorCode maps an HTTP status to a stable snake_case error code. A 409 on
// POST means the resource already exists; on other methods it is a write
// conflict.
func errorCode(method string, status int) string {
	switch status {
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return "invalid_argument"
	case http.StatusUnauthorized:
		return "unauthenticated"
	case http.StatusForbidden:
		return "permission_denied"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusConflict:
		if method == http.MethodPost {
			return "already_exists"
		}
		return "aborted"
	case http.StatusPreconditionFailed:
		return "failed_precondition"
	case http.StatusRequestEntityTooLarge, http.StatusTooManyRequests:
		return "resource_exhausted"
	case http.StatusInternalServerError:
		return "internal"
	case http.StatusNotImplemented:
		return "unimplemented"
	case http.StatusBadGateway, http.StatusServiceUnavailable:
		return "unavailable"
	case http.StatusGatewayTimeout:
		return "deadline_exceeded"
	default:
		return "unknown"
	}
}

// IsNotFound reports whether err is an API error with code "not_found".
func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Code == "not_found"
}

// IsAlreadyExists reports whether err is an API error with code "already_exists".
func IsAlreadyExists(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Code == "already_exists"
}
