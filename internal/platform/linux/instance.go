//go:build linux && !android

package linux

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

type unixListener struct {
	fd int
}

func listenUnixSocket(path string) (*unixListener, error) {
	fd, err := syscall.Socket(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	if err := syscall.Bind(fd, &syscall.SockaddrUnix{Name: path}); err != nil {
		_ = syscall.Close(fd)
		return nil, err
	}
	if err := syscall.Listen(fd, 16); err != nil {
		_ = syscall.Close(fd)
		return nil, err
	}
	return &unixListener{fd: fd}, nil
}

func (l *unixListener) close() error {
	_ = syscall.Shutdown(l.fd, syscall.SHUT_RDWR)
	return syscall.Close(l.fd)
}

// instance is what the first copy of an app holds: an exclusive lock on its lock file (instancePath), which ends with the process however it ends, and the Unix socket later launches hand their files and links to. Messages received before the GTK window exists wait in pending until Run installs the delivery function.
type instance struct {
	lock     *os.File
	listener *unixListener
	path     string
	done     chan struct{}
	once     sync.Once

	mu      sync.Mutex
	deliver func(engine.Launch)
	pending []engine.Launch
}

// claimInstance makes this process the owner, or hands its launch to the owner and reports that the caller should exit. The lock decides, as Windows' mutex does: whoever holds it owns the app ID and key, so two launches at once never both start an engine, and a socket a dead process left behind is replaced without asking it.
func claimInstance(id, key string, args engine.Launch) (*instance, bool) {
	path, err := instancePath(id, key)
	if err != nil {
		log.Printf("nsgo: single-instance setup: %v", err)
		return nil, false
	}
	lock, err := os.OpenFile(path+".lock", os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		log.Printf("nsgo: single-instance lock: %v", err)
		return nil, false
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		lock.Close()
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			log.Printf("nsgo: single-instance lock: %v", err)
			return nil, false
		}
		if !sendInstance(path, args) {
			log.Printf("nsgo: could not hand the launch to the running instance")
		}
		return nil, true
	}
	i := &instance{lock: lock, path: path, done: make(chan struct{})}
	_ = os.Remove(path)
	listener, err := listenUnixSocket(path)
	if err != nil {
		// The lock stays held, so later launches still find this owner, which hears none of them.
		log.Printf("nsgo: single-instance listener: %v", err)
		return i, false
	}
	_ = os.Chmod(path, 0o600)
	i.listener = listener
	go i.serve()
	return i, false
}

// instancePath is the socket of app id and key, beside its lock (the path with ".lock"), in a directory only this user may write and only this host sees: $XDG_RUNTIME_DIR, or a private directory in the temporary one. A directory another user could write would let them take the launches, and one on a network share, as a home directory can be, would let a copy on another host hold the lock. The name is a digest of both, as Linux limits a Unix socket's address to 108 bytes.
//
// In a Flatpak sandbox it is $XDG_RUNTIME_DIR/app/$FLATPAK_ID, the directory Flatpak shares between the app's instances: before Flatpak 1.11.1 each instance has an empty $XDG_RUNTIME_DIR of its own, so every launch there would own the app. Where that directory is missing, or too deep for the address, as a long app ID can make it, $XDG_RUNTIME_DIR is used, which Flatpak 1.11.1 and later share between the app's instances too.
func instancePath(id, key string) (string, error) {
	identity := id
	if key != "" {
		identity += "\x00" + key
	}
	digest := driver.Sum256([]byte(identity))
	name := fmt.Sprintf("nsgo-%x.sock", digest[:12])
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if app := os.Getenv("FLATPAK_ID"); dir != "" && app != "" {
		if shared := filepath.Join(dir, "app", app); len(filepath.Join(shared, name)) < 100 && privateDir(shared) == nil {
			dir = shared
		}
	}
	if dir == "" || privateDir(dir) != nil {
		dir = filepath.Join(os.TempDir(), fmt.Sprintf("nsgo-%d", os.Getuid()))
		if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
			return "", err
		}
		if err := privateDir(dir); err != nil {
			return "", err
		}
	}
	path := filepath.Join(dir, name)
	if len(path) >= 100 {
		return "", fmt.Errorf("%s: too long for a socket address", path)
	}
	return path, nil
}

// privateDir reports why dir is not a directory, not a symbolic link, of this user's that no one else may enter.
func privateDir(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	switch {
	case !info.IsDir():
		return fmt.Errorf("%s: not a directory", dir)
	case !ok || int(st.Uid) != os.Getuid():
		return fmt.Errorf("%s: not owned by this user", dir)
	case info.Mode().Perm()&0o077 != 0:
		return fmt.Errorf("%s: open to other users (%v)", dir, info.Mode().Perm())
	}
	return nil
}

// sendInstance hands args to the owner, retrying while the owner, which already holds the lock, may not be listening yet.
func sendInstance(path string, args engine.Launch) bool {
	payload := engine.MarshalLaunchJSON(args, "")
	for range 20 {
		fd, err := syscall.Socket(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
		if err != nil {
			return false
		}
		_ = syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, syscall.SO_SNDTIMEO, &syscall.Timeval{Sec: 1})
		err = syscall.Connect(fd, &syscall.SockaddrUnix{Name: path})
		if err == nil {
			err = writeAllFD(fd, payload)
			_ = syscall.Close(fd)
			return err == nil
		}
		_ = syscall.Close(fd)
		time.Sleep(25 * time.Millisecond)
	}
	return false
}

func writeAllFD(fd int, data []byte) error {
	for len(data) > 0 {
		n, err := syscall.Write(fd, data)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return err
		}
		data = data[n:]
	}
	return nil
}

func readAllFD(fd int, limit int) []byte {
	var out []byte
	var buf [4096]byte
	for len(out) < limit {
		n, err := syscall.Read(fd, buf[:])
		if n > 0 {
			remain := limit - len(out)
			if n > remain {
				n = remain
			}
			out = append(out, buf[:n]...)
		}
		if err == syscall.EINTR {
			continue
		}
		if err != nil || n == 0 {
			break
		}
	}
	return out
}

func (i *instance) serve() {
	for {
		fd, _, err := syscall.Accept(i.listener.fd)
		if err != nil {
			if err == syscall.EINTR {
				continue
			}
			select {
			case <-i.done:
				return
			default:
			}
			continue
		}
		_ = syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, syscall.SO_RCVTIMEO, &syscall.Timeval{Sec: 5})
		data := readAllFD(fd, 1<<20)
		_ = syscall.Close(fd)
		if args, _, err := engine.UnmarshalLaunchJSON(data); err == nil {
			i.enqueue(args)
		}
	}
}

func (i *instance) enqueue(args engine.Launch) {
	i.mu.Lock()
	if i.deliver == nil {
		i.pending = append(i.pending, args)
		i.mu.Unlock()
		return
	}
	deliver := i.deliver
	i.mu.Unlock()
	deliver(args)
}

func (i *instance) setDelivery(deliver func(engine.Launch)) {
	i.mu.Lock()
	i.deliver = deliver
	pending := i.pending
	i.pending = nil
	i.mu.Unlock()
	for _, args := range pending {
		deliver(args)
	}
}

func (i *instance) close() {
	if i == nil {
		return
	}
	i.once.Do(func() {
		close(i.done)
		if i.listener != nil {
			_ = i.listener.close()
			_ = os.Remove(i.path)
		}
		_ = i.lock.Close()
	})
}
