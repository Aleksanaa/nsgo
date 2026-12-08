//go:build android

package android

import (
	"encoding/json"
	"testing"
)

func TestAttestUnavailableReply(t *testing.T) {
	reply := attestUnavailable([]byte(`{"op":"integrityToken","id":9,"requestHash":"abc"}`))
	var got struct {
		Type  string `json:"type"`
		ID    uint64 `json:"id"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(reply, &got); err != nil {
		t.Fatalf("unmarshal %q: %v", reply, err)
	}
	if got.Type != "token" || got.ID != 9 || got.Error != "unavailable" {
		t.Fatalf("reply = %+v, want token id 9 error unavailable", got)
	}
}
