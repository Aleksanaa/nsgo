package engine

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
)

// AppDirs returns app id's data, cache and logs directories on this system: Application Support, Caches and, on macOS, Logs in Library on Apple platforms, %APPDATA%, %LOCALAPPDATA% and its Logs on Windows, XDG_DATA_HOME, XDG_CACHE_HOME and XDG_STATE_HOME on Linux, each with a directory named by id, or "default" when id names no directory. Android's runtime supplies the app's data and cache directories. On iOS, watchOS and Android, logs go in the data directory. All are "" on the web.
func AppDirs(id string) (data, cache, logs string) {
	return appDirs(runtime.GOOS, id, os.Getenv)
}

// AppGroupDirs returns an iOS app's directories with persistent data and
// logs in the App Group container shared with its App Clip. The cache
// stays in the bundle's sandbox, so purging it cannot discard shared data.
func AppGroupDirs(id, container string) (data, cache, logs string) {
	_, cache, _ = AppDirs(id)
	data = filepath.Join(container, "Library", "Application Support", "NSGo")
	return data, cache, filepath.Join(data, "logs")
}

func appDirs(goos, id string, env func(string) string) (data, cache, logs string) {
	home := env("HOME")
	under := func(dir, rest string) string {
		if dir == "" {
			return ""
		}
		return filepath.Join(dir, rest)
	}
	switch goos {
	case "android":
		data, cache = env("NSGO_DATA_DIR"), env("NSGO_CACHE_DIR")
		return data, cache, under(data, "logs")
	case "js":
		return "", "", ""
	case "darwin", "ios":
		data, cache = under(home, "Library/Application Support"), under(home, "Library/Caches")
		if goos == "darwin" {
			logs = under(home, "Library/Logs")
		}
	case "windows":
		data, cache = env("APPDATA"), env("LOCALAPPDATA")
	default:
		data, cache, logs = env("XDG_DATA_HOME"), env("XDG_CACHE_HOME"), env("XDG_STATE_HOME")
		if data == "" {
			data = under(home, ".local/share")
		}
		if cache == "" {
			cache = under(home, ".cache")
		}
		if logs == "" {
			logs = under(home, ".local/state")
		}
	}
	name := appDirName(id)
	data, cache, logs = under(data, name), under(cache, name), under(logs, name)
	switch goos {
	case "windows":
		// Local, not roaming: logs stay on the machine that wrote them.
		logs = under(cache, "Logs")
	case "ios":
		// Not under Caches, which the system purges.
		logs = under(data, "logs")
	}
	return data, cache, logs
}

// appDirName is the directory of app id: the id, or "default" for an id
// that is empty or would leave the directory it is joined to.
func appDirName(id string) string {
	if id == "" || id == "." || id == ".." || strings.ContainsAny(id, "/\\\x00") {
		return "default"
	}
	return id
}

// NewStorage returns a store kept by backend, for platforms that keep the
// app's entries themselves, such as in the browser's localStorage.
func NewStorage(backend driver.StorageBackend) *core.Store {
	return NewStorageWithQuota(backend, 0)
}

// NewStorageWithQuota is NewStorage with an app quota in bytes.
func NewStorageWithQuota(backend driver.StorageBackend, quota int) *core.Store {
	if backend == nil {
		return core.NewStoreWithQuota(nil, quota)
	}
	return core.NewStoreWithQuota(storageBackend{backend}, quota)
}

// storageBackend adapts the platform's private persistence messages to the
// host-facing contract core owns.
type storageBackend struct {
	driver.StorageBackend
}

func (b storageBackend) Write(c core.StorageChange) {
	_ = b.WriteErr(c)
}

func (b storageBackend) WriteErr(c core.StorageChange) error {
	var op driver.StorageOp
	switch c.Op {
	case core.StorageSet:
		op = driver.StorageSet
	case core.StorageRemove:
		op = driver.StorageRemove
	case core.StorageClear:
		op = driver.StorageClear
	default:
		return nil
	}
	change := driver.StorageChange{Op: op, Key: c.Key, Value: c.Value}
	if checked, ok := b.StorageBackend.(driver.StorageBackendWithErrors); ok {
		return checked.WriteErr(change)
	}
	b.StorageBackend.Write(change)
	return nil
}

// OpenFileStorage returns the store kept in dir/storage.json: the one
// already open in this process, so every engine of the app shares it, or
// a new one. The directory is made on the first write.
func OpenFileStorage(dir string) *core.Store {
	path := filepath.Join(dir, "storage.json")
	openMu.Lock()
	defer openMu.Unlock()
	if s := open[path]; s != nil {
		return s
	}
	f := &fileStorage{path: path}
	f.idle = sync.NewCond(&f.mu)
	s := NewStorage(f)
	open[path] = s
	files = append(files, f)
	return s
}

var (
	openMu sync.Mutex
	open   = map[string]*core.Store{}
	files  []*fileStorage
)

// SyncStorage waits until every change made so far to the stores
// OpenFileStorage returned is written. Platforms call it as the process
// ends, which would otherwise cut the last write short.
func SyncStorage() {
	openMu.Lock()
	all := slices.Clone(files)
	openMu.Unlock()
	for _, f := range all {
		f.mu.Lock()
		for f.writing {
			f.idle.Wait()
		}
		f.mu.Unlock()
	}
}

// fileStorage keeps the entries as one JSON object, rewritten whole on a
// goroutine of its own after changes: to a temporary file, then renamed
// over it, so a crash leaves the old file or the new one.
type fileStorage struct {
	path string

	mu      sync.Mutex
	entries map[string]string // as changed so far
	dirty   bool
	writing bool
	idle    *sync.Cond // signaled when writing stops
}

func (f *fileStorage) Load() (map[string]string, error) {
	entries, err := f.read()
	if err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.entries = maps.Clone(entries)
	if f.entries == nil {
		f.entries = map[string]string{}
	}
	return entries, nil
}

// read returns the file's entries. A file that reads but does not parse is
// set aside as storage.json.corrupt rather than left for the next write to
// replace. Only a successfully quarantined file can start an empty store.
func (f *fileStorage) read() (map[string]string, error) {
	data, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	entries, err := decodeStringMap(data)
	if err != nil {
		aside := f.path + ".corrupt"
		if rerr := os.Rename(f.path, aside); rerr != nil {
			return nil, fmt.Errorf("%s: %w; it could not be set aside (%v)", f.path, err, rerr)
		}
		logging.Errorf("nsgo: the app's storage could not be parsed: %v; it was set aside as %s", err, aside)
		return nil, nil
	}
	return entries, nil
}

func (f *fileStorage) Write(c driver.StorageChange) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch c.Op {
	case driver.StorageSet:
		f.entries[c.Key] = c.Value
	case driver.StorageRemove:
		delete(f.entries, c.Key)
	case driver.StorageClear:
		clear(f.entries)
	}
	f.dirty = true
	if !f.writing {
		f.writing = true
		go f.flush()
	}
}

// flush writes the entries until no change is left unwritten, so a burst
// of changes costs one or two writes.
func (f *fileStorage) flush() {
	for {
		f.mu.Lock()
		if !f.dirty {
			f.writing = false
			f.idle.Broadcast()
			f.mu.Unlock()
			return
		}
		f.dirty = false
		data := encodeStringMap(f.entries)
		f.mu.Unlock()
		err := writeFile(f.path, data)
		if err != nil {
			logging.Errorf("nsgo: the app's storage could not be written: %v", err)
		}
	}
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	file, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	if err == nil {
		err = file.Sync()
	}
	if cerr := file.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

// SetDirs sets the app's directories and keeps its storage in a file in
// data, unless data is "".
func (o *Options) SetDirs(data, cache, logs string) {
	o.DataDir, o.CacheDir, o.LogsDir = data, cache, logs
	if data != "" {
		o.Storage = OpenFileStorage(data)
	}
}
