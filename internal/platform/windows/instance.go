//go:build windows

package windows

import (
	"errors"
	"fmt"
	"log"
	"sync"
	"syscall"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

const (
	instanceMutexExists   = 183 // ERROR_ALREADY_EXISTS
	instancePipeConnected = 535 // ERROR_PIPE_CONNECTED
	instancePipeNoData    = 232 // ERROR_NO_DATA
	instanceInvalidHandle = ^uintptr(0)

	instanceGenericWrite        = 0x40000000
	instanceOpenExisting        = 3
	instancePipeAccessInbound   = 0x00000001
	instancePipeTypeMessage     = 0x00000004
	instancePipeReadmodeMessage = 0x00000002
	instancePipeWait            = 0x00000000
	instanceFirstPipeInstance   = 0x00080000
)

var (
	createMutexW        = kernel32.NewProc("CreateMutexW")
	createNamedPipeW    = kernel32.NewProc("CreateNamedPipeW")
	connectNamedPipe    = kernel32.NewProc("ConnectNamedPipe")
	disconnectNamedPipe = kernel32.NewProc("DisconnectNamedPipe")
	createFileW         = kernel32.NewProc("CreateFileW")
	readFile            = kernel32.NewProc("ReadFile")
	writeFile           = kernel32.NewProc("WriteFile")
	closeHandle         = kernel32.NewProc("CloseHandle")
	sleep               = kernel32.NewProc("Sleep")
	processIDToSession  = kernel32.NewProc("ProcessIdToSessionId")

	getNamedPipeServerProcessID = kernel32.NewProc("GetNamedPipeServerProcessId")
	allowSetForegroundWindow    = user32.NewProc("AllowSetForegroundWindow")
)

// instance is a named mutex and its message pipe. The mutex prevents a second engine even while the first window is still being created; pending pipe messages wait until Run installs the delivery function.
type instance struct {
	mutex uintptr
	name  *uint16
	done  chan struct{}
	once  sync.Once

	mu      sync.Mutex
	deliver func(launch)
	pending []launch
}

// launch is what a launch hands the running app: the files and links it names and the label of the Jump List task it chose, if any.
type launch struct {
	engine.Launch
	Task string `json:"task,omitempty"`
}

func claimInstance(id, key string, args launch) (*instance, bool) {
	mutexName, pipeName := instanceNames(id, key)
	h, _, err := createMutexW.Call(0, 1, uintptr(unsafe.Pointer(mutexName)))
	if h == 0 {
		log.Printf("nsgo: single-instance mutex: %v", err)
		return nil, false
	}
	if err == syscall.Errno(instanceMutexExists) {
		closeHandle.Call(h)
		if err := sendInstance(pipeName, args); err != nil {
			log.Printf("nsgo: could not hand launch to the running instance: %v", err)
		}
		return nil, true
	}
	i := &instance{mutex: h, name: pipeName, done: make(chan struct{})}
	go i.serve()
	return i, false
}

// instanceNames are the mutex and pipe of app id and key in this logon session. Local\ mutexes are per session already; pipe names are machine-wide, so the pipe's carries the session too, or a second user's launch would reach the first user's app.
func instanceNames(id, key string) (*uint16, *uint16) {
	identity := id
	if key != "" {
		identity += "\x00" + key
	}
	digest := driver.Sum256([]byte(identity))
	var session uint32
	processIDToSession.Call(uintptr(syscall.Getpid()), uintptr(unsafe.Pointer(&session)))
	name := fmt.Sprintf("NSGo-%x", digest[:12])
	return wide("Local\\" + name), wide(fmt.Sprintf("\\\\.\\pipe\\%s-%d", name, session))
}

func sendInstance(name *uint16, args launch) error {
	payload, err := marshalInstanceLaunch(args.Launch, args.Task)
	if err != nil {
		return err
	}
	var lastErr error
	for range 20 {
		h, _, err := createFileW.Call(uintptr(unsafe.Pointer(name)), instanceGenericWrite, 0, 0,
			instanceOpenExisting, 0, 0)
		if h != instanceInvalidHandle {
			// The running app brings its window to the front as it hears the launch, which Windows refuses a background process unless the foreground one, this launch, lets it.
			var owner uint32
			if ok, _, _ := getNamedPipeServerProcessID.Call(h, uintptr(unsafe.Pointer(&owner))); ok != 0 {
				allowSetForegroundWindow.Call(uintptr(owner))
			}
			var written uint32
			// WriteFile reports success by a nonzero result; LazyProc.Call's error is never nil.
			ok, _, writeErr := writeFile.Call(h, uintptr(unsafe.Pointer(&payload[0])), uintptr(len(payload)), uintptr(unsafe.Pointer(&written)), 0)
			closeHandle.Call(h)
			if ok == 0 {
				return fmt.Errorf("write instance pipe: %w", writeErr)
			}
			if written != uint32(len(payload)) {
				return fmt.Errorf("short write to instance pipe (%d of %d bytes)", written, len(payload))
			}
			return nil
		}
		lastErr = err
		// The first process may still be creating its pipe. Retry briefly; a
		// mutex owner is authoritative even if it never reaches its loop.
		sleep.Call(50)
	}
	return fmt.Errorf("connect instance pipe: %w", lastErr)
}

func (i *instance) serve() {
	for {
		pipe, err := createInstancePipe(i.name)
		if pipe == instanceInvalidHandle {
			log.Printf("nsgo: single-instance pipe: %v", err)
			return
		}
		args, received := receiveInstance(pipe)
		closeHandle.Call(pipe)
		select {
		case <-i.done:
			return
		default:
		}
		if received {
			i.enqueue(args)
		}
	}
}

// createInstancePipe creates the one inbound instance of the pipe name; FILE_FLAG_FIRST_PIPE_INSTANCE makes sure only the mutex's owner may serve this name.
func createInstancePipe(name *uint16) (uintptr, error) {
	pipe, _, err := createNamedPipeW.Call(uintptr(unsafe.Pointer(name)),
		instancePipeAccessInbound|instanceFirstPipeInstance, instancePipeTypeMessage|instancePipeReadmodeMessage|instancePipeWait,
		1, 64<<10, 64<<10, 0, 0)
	return pipe, err
}

// receiveInstance waits for one launch to connect to pipe and reads the message it wrote. A sender connects, writes and closes in one go, so it may be done before ConnectNamedPipe is called: ConnectNamedPipe then fails with ERROR_PIPE_CONNECTED if the sender is still connected, or ERROR_NO_DATA if it has already closed its end, and in both cases its message is waiting in the pipe's buffer to be read (CPython's multiprocessing handles the second case the same way, bpo-14725).
func receiveInstance(pipe uintptr) (launch, bool) {
	var args launch
	connected, _, err := connectNamedPipe.Call(pipe, 0)
	if connected == 0 && err != syscall.Errno(instancePipeConnected) && err != syscall.Errno(instancePipeNoData) {
		return args, false
	}
	defer disconnectNamedPipe.Call(pipe)
	data, err := readInstanceMessage(engine.MaxLaunchPayload, instanceReadChunk, func(dst []byte) (int, bool, error) {
		var read uint32
		ok, _, callErr := readFile.Call(pipe, uintptr(unsafe.Pointer(&dst[0])), uintptr(len(dst)), uintptr(unsafe.Pointer(&read)), 0)
		if ok == 0 {
			if callErr == syscall.Errno(instancePipeMoreData) {
				return int(read), true, nil
			}
			return 0, false, callErr
		}
		return int(read), false, nil
	})
	if err != nil {
		if errors.Is(err, errInstancePayloadTooLarge) {
			log.Printf("nsgo: ignoring launch handoff: %v", err)
		}
		return args, false
	}
	l, task, err := engine.UnmarshalLaunchJSON(data)
	if err != nil {
		return args, false
	}
	return launch{Launch: l, Task: task}, true
}

func (i *instance) enqueue(args launch) {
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

func (i *instance) setDelivery(deliver func(launch)) {
	i.mu.Lock()
	i.deliver = deliver
	pending := i.pending
	i.pending = nil
	i.mu.Unlock()
	for _, args := range pending {
		deliver(args)
	}
}

// close gives up the mutex and ends serve: it connects to the pipe once, so the ConnectNamedPipe serve waits in returns and serve closes its own handle.
func (i *instance) close() {
	if i == nil {
		return
	}
	i.once.Do(func() {
		close(i.done)
		if h, _, _ := createFileW.Call(uintptr(unsafe.Pointer(i.name)), instanceGenericWrite, 0, 0,
			instanceOpenExisting, 0, 0); h != instanceInvalidHandle {
			closeHandle.Call(h)
		}
		closeHandle.Call(i.mutex)
	})
}
