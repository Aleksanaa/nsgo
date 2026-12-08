//go:build unix

package linux

import (
	"io"
	"os"
	"syscall"
	"time"
)

type pipeWireUnixConn struct {
	fd int
}

func (c *pipeWireUnixConn) Read(p []byte) (int, error)  { return syscall.Read(c.fd, p) }
func (c *pipeWireUnixConn) Write(p []byte) (int, error) { return syscall.Write(c.fd, p) }
func (c *pipeWireUnixConn) Close() error                { return syscall.Close(c.fd) }

func (c *pipeWireUnixConn) SetDeadline(t time.Time) error {
	d := time.Until(t)
	if d <= 0 {
		d = time.Millisecond
	}
	tv := syscall.NsecToTimeval(d.Nanoseconds())
	_ = syscall.SetsockoptTimeval(c.fd, syscall.SOL_SOCKET, syscall.SO_RCVTIMEO, &tv)
	_ = syscall.SetsockoptTimeval(c.fd, syscall.SOL_SOCKET, syscall.SO_SNDTIMEO, &tv)
	return nil
}

func dialPipeWireUnix(path string, timeout time.Duration) (io.ReadWriteCloser, error) {
	fd, err := syscall.Socket(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		return nil, err
	}
	syscall.CloseOnExec(fd)
	if timeout > 0 {
		tv := syscall.NsecToTimeval(timeout.Nanoseconds())
		_ = syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, syscall.SO_RCVTIMEO, &tv)
		_ = syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, syscall.SO_SNDTIMEO, &tv)
	}
	if err := syscall.Connect(fd, &syscall.SockaddrUnix{Name: path}); err != nil {
		_ = syscall.Close(fd)
		if err == syscall.EACCES || err == syscall.EPERM {
			return nil, os.ErrPermission
		}
		return nil, err
	}
	return &pipeWireUnixConn{fd: fd}, nil
}
