package harmonyos

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// pickedFolder is what the host reports for a folder the user picked: the
// name it showed and the URI its files are read through.
type pickedFolder struct {
	Name string `json:"n"`
	URI  string `json:"u"`
}

// folderSource reads a picked folder through the host's synchronous
// bridge, as Android's tree reads one through Java. read is a field so a
// test can answer it without the WebAssembly runtime.
type folderSource struct {
	uri  string
	read func(method, uri, name string) string
}

// listedFolder is one entry the host lists in a folder.
type listedFolder struct {
	Name string `json:"n"`
	Dir  bool   `json:"d"`
	Size int64  `json:"s"`
}

// folderReply is the JSON envelope the ArkTS host returns to distinguish
// success from read/list errors (e.g. {"ok":true,"data":"..."} or
// {"ok":false,"err":"...","code":13900012}).
type folderReply struct {
	OK      bool           `json:"ok"`
	Data    string         `json:"data"`
	Entries []listedFolder `json:"entries"`
	Err     string         `json:"err"`
	Code    int            `json:"code"`
}

func folderHostError(msg string, code int) error {
	base := msg
	if base == "" {
		if code != 0 {
			base = fmt.Sprintf("harmonyos folder error %d", code)
		} else {
			base = "harmonyos folder read failed"
		}
	}
	lower := strings.ToLower(msg)
	switch code {
	case 2, 13900002: // ENOENT (POSIX / OpenHarmony @ohos.file.fs)
		return fmt.Errorf("%w: %s", fs.ErrNotExist, base)
	case 1, 13, 201, 13900001, 13900012: // EPERM / EACCES / OHOS permission denied
		return fmt.Errorf("%w: %s", fs.ErrPermission, base)
	case 17, 13900015: // EEXIST
		return fmt.Errorf("%w: %s", fs.ErrExist, base)
	case 22, 401, 13900020: // EINVAL / OHOS parameter error
		return fmt.Errorf("%w: %s", fs.ErrInvalid, base)
	}
	switch {
	case strings.Contains(lower, "enoent") || strings.Contains(lower, "no such file") || strings.Contains(lower, "not exist"):
		return fmt.Errorf("%w: %s", fs.ErrNotExist, base)
	case strings.Contains(lower, "eacces") || strings.Contains(lower, "eperm") || strings.Contains(lower, "permission") || strings.Contains(lower, "denied"):
		return fmt.Errorf("%w: %s", fs.ErrPermission, base)
	case strings.Contains(lower, "eexist"):
		return fmt.Errorf("%w: %s", fs.ErrExist, base)
	case strings.Contains(lower, "einval"):
		return fmt.Errorf("%w: %s", fs.ErrInvalid, base)
	}
	return errors.New(base)
}

func (f *folderSource) List(name string, e driver.FolderEntry) ([]driver.FolderEntry, error) {
	raw := strings.TrimSpace(f.read("listdir", f.uri, name))
	if raw == "" {
		return nil, errors.New("harmonyos: listdir returned empty response")
	}
	var in []listedFolder
	if strings.HasPrefix(raw, "{") {
		var reply folderReply
		if err := json.Unmarshal([]byte(raw), &reply); err != nil {
			return nil, err
		}
		if !reply.OK || reply.Err != "" || reply.Code != 0 {
			return nil, folderHostError(reply.Err, reply.Code)
		}
		in = reply.Entries
	} else if strings.HasPrefix(raw, "[") {
		if err := json.Unmarshal([]byte(raw), &in); err != nil {
			return nil, err
		}
	} else {
		return nil, errors.New("harmonyos: malformed listdir response")
	}
	out := make([]driver.FolderEntry, 0, len(in))
	for _, x := range in {
		out = append(out, driver.FolderEntry{Name: x.Name, Dir: x.Dir, Size: x.Size})
	}
	return out, nil
}

func (f *folderSource) Open(name string, e driver.FolderEntry) (io.ReadSeekCloser, error) {
	raw := f.read("readfile", f.uri, name)
	trimmed := strings.TrimSpace(raw)
	encoded := raw
	if strings.HasPrefix(trimmed, "{") {
		var reply folderReply
		if err := json.Unmarshal([]byte(trimmed), &reply); err != nil {
			return nil, err
		}
		if !reply.OK || reply.Err != "" || reply.Code != 0 {
			return nil, folderHostError(reply.Err, reply.Code)
		}
		encoded = reply.Data
	} else if raw == "" && e.Size > 0 {
		// Older committed hosts catch readfile errors and return ""; refuse
		// to silently turn a non-empty file into zero bytes.
		return nil, fmt.Errorf("harmonyos: readfile returned empty data for %d-byte file", e.Size)
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, err
	}
	return readSeekCloser{Reader: bytes.NewReader(data)}, nil
}

// readSeekCloser is a file's bytes as an fs.File the app reads.
type readSeekCloser struct {
	*bytes.Reader
}

func (readSeekCloser) Close() error { return nil }
