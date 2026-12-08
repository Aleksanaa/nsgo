package android

import (
	"encoding/json"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type ageSignalsRequest struct {
	Surface uint32 `json:"surface"`
	Count   uint32 `json:"count"`
}

type ageSignalsReply struct {
	Surface     uint32 `json:"surface"`
	Count       uint32 `json:"count"`
	Lower       int    `json:"lower"`
	Upper       int    `json:"upper"`
	Declared    string `json:"declared"`
	Supervision string `json:"supervision"`
	Declined    bool   `json:"declined"`
	InstallID   string `json:"installId"`
	Error       string `json:"error"`
	Message     string `json:"message"`
}

func encodeAgeSignalsRequest(surfaceID, count uint32) ([]byte, error) {
	return json.Marshal(ageSignalsRequest{Surface: surfaceID, Count: count})
}

func decodeAgeSignalsReply(payload []byte) (uint32, driver.Event, bool) {
	var r ageSignalsReply
	if err := json.Unmarshal(payload, &r); err != nil {
		return 0, driver.Event{}, false
	}
	ans := &driver.AgeRangeAnswer{
		Error:   r.Error,
		Message: r.Message,
		Range: driver.AgeRange{
			Lower:       r.Lower,
			Upper:       r.Upper,
			Declared:    parseAgeDeclaration(r.Declared),
			Supervision: parseAgeSupervision(r.Supervision),
			Declined:    r.Declined,
			InstallID:   r.InstallID,
		},
	}
	return r.Surface, driver.Event{Kind: driver.EventAgeRange, Count: r.Count, Data: ans}, true
}

func parseAgeDeclaration(s string) driver.AgeDeclaration {
	switch s {
	case "selfDeclared":
		return driver.AgeSelfDeclared
	case "guardianDeclared":
		return driver.AgeGuardianDeclared
	case "verified":
		return driver.AgeVerified
	default:
		return driver.AgeUnknown
	}
}

func parseAgeSupervision(s string) driver.AgeSupervision {
	switch s {
	case "active":
		return driver.AgeSupervisionActive
	case "approvalPending":
		return driver.AgeSupervisionApprovalPending
	case "approvalDenied":
		return driver.AgeSupervisionApprovalDenied
	default:
		return driver.AgeSupervisionNone
	}
}
