package http

import "fmt"

type HTTPError struct {
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("http request failed with status %d: %s", e.StatusCode, e.Body)
}