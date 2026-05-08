package d1http

import (
	"errors"
	"fmt"
	"net/http"
)

type APIError struct {
	StatusCode int
	Errors     []ResponseInfo
	Messages   []ResponseInfo
	Body       string
}

func (e *APIError) Error() string {
	if len(e.Errors) > 0 {
		return fmt.Sprintf("cloudflare api error %d: %s", e.StatusCode, e.Errors[0].Message)
	}
	if e.Body != "" {
		return fmt.Sprintf("cloudflare api error %d: %s", e.StatusCode, e.Body)
	}
	return fmt.Sprintf("cloudflare api error %d", e.StatusCode)
}

func IsRateLimited(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusTooManyRequests
}

func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}

func IsRetryable(err error) bool {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	return apiErr.StatusCode == http.StatusTooManyRequests || apiErr.StatusCode >= 500
}
