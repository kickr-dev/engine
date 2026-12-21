package generator

import (
	"errors"
	"fmt"
	"io"
	"net/http"
)

var (
	// ErrInvalidResponse is returned when an HTTP request response status isn't 2XX or its body exceeds 1 MiB.
	//
	// When the status isn't 2XX, the response body (quoted and truncated to 512 bytes) is included in the error message.
	ErrInvalidResponse = errors.New("invalid response from api")

	// ErrNoClient is returned when input HTTP client is nil.
	ErrNoClient = errors.New("no client provided")
)

const (
	// maxBodySize is the maximum size of an HTTP response body read by fetch functions.
	maxBodySize = 1 << 20

	// maxErrorBodySize is the maximum size of an HTTP response body included in an ErrInvalidResponse message.
	maxErrorBodySize = 512
)

// readBody reads the response body up to maxBodySize,
// returning ErrInvalidResponse when the response status isn't 2XX or the body is larger.
func readBody(response *http.Response, endpoint string) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(response.Body, maxBodySize+1))
	if err != nil {
		return nil, fmt.Errorf("read all: %w", err)
	}
	if response.StatusCode/100 != 2 {
		// quoted to neutralize terminal escape sequences sent by the server
		return nil, fmt.Errorf("invalid response from '%s': %q: %w", endpoint, body[:min(len(body), maxErrorBodySize)], ErrInvalidResponse)
	}
	if len(body) > maxBodySize {
		return nil, fmt.Errorf("response from '%s' exceeds %d bytes: %w", endpoint, maxBodySize, ErrInvalidResponse)
	}
	return body, nil
}
