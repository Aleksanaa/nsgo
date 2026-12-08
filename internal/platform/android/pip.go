package android

import (
	"encoding/json"
	"strconv"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func pictureInPictureCommandJSON(command, token uint32) string {
	var b []byte
	b = append(b, `{"command":`...)
	b = strconv.AppendUint(b, uint64(command), 10)
	b = append(b, `,"token":`...)
	b = strconv.AppendUint(b, uint64(token), 10)
	b = append(b, '}')
	return string(b)
}

func readPictureInPictureEvent(data string) (*driver.PictureInPictureEvent, bool) {
	var event driver.PictureInPictureEvent
	err := json.Unmarshal([]byte(data), &event)
	return &event, err == nil
}
