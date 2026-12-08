package automation

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

const (
	// ListAppResources asks for the running graph's app-defined resources.
	ListAppResources = "_nsgo/list-app-resources"
	// ReadAppResource reads one app-defined resource by URI.
	ReadAppResource = "_nsgo/read-app-resource"
)

// AppResource is the published description of a read-only resource the app registered.
type AppResource struct {
	URI         string `json:"uri"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	MIMEType    string `json:"mimeType,omitempty"`
}

// ReadAppResourceParams names the app resource to read.
type ReadAppResourceParams struct {
	URI string `json:"uri"`
}

// AppResourceContent is the wire representation of a read resource.
// When Blob is non-nil, the resource is binary; otherwise Text is used, even when empty.
type AppResourceContent struct {
	URI      string `json:"uri"`
	MIMEType string `json:"mimeType,omitempty"`
	Text     string `json:"text,omitempty"`
	Blob     []byte `json:"blob,omitzero"`
}

// ErrUnknownAppResource reports that no resource is registered for the requested URI.
var ErrUnknownAppResource = errors.New("automation: unknown app resource")

// ValidateAppResource checks the published URI and name of an app resource.
func ValidateAppResource(r AppResource) error {
	if r.URI == "" || strings.TrimSpace(r.URI) != r.URI {
		return fmt.Errorf("automation: invalid resource URI %q", r.URI)
	}
	u, err := url.Parse(r.URI)
	if err != nil || u.Scheme == "" || (u.Opaque == "" && u.Host == "" && u.Path == "") {
		return fmt.Errorf("automation: invalid resource URI %q", r.URI)
	}
	if strings.TrimSpace(r.Name) == "" {
		return fmt.Errorf("automation: resource %q needs a name", r.URI)
	}
	return nil
}
