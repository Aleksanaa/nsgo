//go:build nsgodev

package core

import (
	"io"

	"github.com/nsgo-dev/nsgo/internal/devtools"
)

// DevFetch sends nsgo dev's server, at url, a request with the run's token, and body as contentType when it has one, for code that follows the server as the app runs, as a script runtime follows the bundles it compiles from each save. It returns the response's status code and body, which the caller closes. Only nsgo dev's builds (the nsgodev tag) have it; a mini program's sends the request through its platform's request API.
func DevFetch(method, url, contentType string, body io.Reader) (status int, respBody io.ReadCloser, err error) {
	resp, err := devtools.Fetch(method, url, contentType, body)
	if err != nil {
		return 0, nil, err
	}
	return resp.StatusCode, resp.Body, nil
}
