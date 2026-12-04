package toolplugin

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestServeAnswersTheRequest(t *testing.T) {
	in := strings.NewReader(`{"hook":"build","protocol":1,"name":"fake","dir":"/app","settings":{"limits":"default"}}`)
	var out bytes.Buffer
	err := serve(in, &out, func(req *Request) (*Response, error) {
		var s struct{ Limits string }
		if err := req.Decode(&s); err != nil {
			return nil, err
		}
		if req.Hook != Build || req.Name != "fake" || s.Limits != "default" {
			t.Errorf("the request %+v, settings %+v", req, s)
		}
		return &Response{Tags: []string{"fake_bundled"}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var resp Response
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil || len(resp.Tags) != 1 {
		t.Errorf("the response %s, %v", out.Bytes(), err)
	}
	// No response is an empty one, and a failure writes none.
	out.Reset()
	if err := serve(strings.NewReader(`{"hook":"later"}`), &out, func(*Request) (*Response, error) { return nil, nil }); err != nil || strings.TrimSpace(out.String()) != "{}" {
		t.Errorf("an unknown hook: %q, %v", out.String(), err)
	}
	out.Reset()
	if err := serve(strings.NewReader(`{"hook":"check"}`), &out, func(*Request) (*Response, error) { return nil, errors.New("failed") }); err == nil || out.Len() != 0 {
		t.Errorf("a failure: %q, %v", out.String(), err)
	}
}

func TestDecodeRefusesUnknownSettings(t *testing.T) {
	var s struct{ Limits string }
	if err := (&Request{Name: "fake", Settings: json.RawMessage(`{"limit":"x"}`)}).Decode(&s); err == nil || !strings.Contains(err.Error(), "plugins: fake") {
		t.Errorf("Decode = %v", err)
	}
	if err := (&Request{Settings: json.RawMessage(`null`)}).Decode(&s); err != nil {
		t.Errorf("Decode of no settings = %v", err)
	}
}

func TestHashedName(t *testing.T) {
	if got := HashedName("chunks/a.js", []byte("x")); got != "chunks/a.2d711642b7.js" {
		t.Errorf("HashedName = %q", got)
	}
}
