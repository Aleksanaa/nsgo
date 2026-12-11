//go:build js && wasm

package web

import (
	"context"
	"errors"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/wasmhost"
)

func init() {
	driver.ChunkHost = wasmChunkLoader{}
}

type wasmChunkLoader struct{}

func (wasmChunkLoader) ChunkReady(name string) bool {
	if wasmhost.Field("loadChunk").Type() != js.TypeFunction {
		return true
	}
	ready := wasmhost.Field("chunkReady")
	if ready.Type() != js.TypeFunction {
		return false
	}
	return ready.Invoke(name).Bool()
}

func (wasmChunkLoader) LoadChunk(ctx context.Context, name string) error {
	loadFn := wasmhost.Field("loadChunk")
	if loadFn.Type() != js.TypeFunction {
		return nil
	}
	promise := loadFn.Invoke(name)
	if promise.Type() != js.TypeObject || promise.Get("then").Type() != js.TypeFunction {
		return nil
	}
	done := make(chan error, 1)
	var onResolve, onReject js.Func
	onResolve = js.FuncOf(func(js.Value, []js.Value) any {
		done <- nil
		return nil
	})
	onReject = js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- chunkLoadError(name, args)
		return nil
	})
	promise.Call("then", onResolve, onReject)
	select {
	case err := <-done:
		onResolve.Release()
		onReject.Release()
		return err
	case <-ctx.Done():
		go func() {
			<-done
			onResolve.Release()
			onReject.Release()
		}()
		return ctx.Err()
	}
}

func chunkLoadError(name string, args []js.Value) error {
	msg := "failed to load chunk " + name
	if len(args) == 0 || args[0].IsNull() || args[0].IsUndefined() {
		return errors.New(msg)
	}
	errVal := args[0]
	if m := errVal.Get("message"); m.Type() == js.TypeString && m.String() != "" {
		msg = m.String()
	} else {
		msg = errVal.String()
	}
	if errVal.Type() == js.TypeObject {
		if errName := errVal.Get("name"); errName.Type() == js.TypeString && errName.String() == "ChunkVersionMismatchError" {
			chunkErr := &driver.ChunkVersionMismatchError{
				Chunk:   name,
				Message: msg,
			}
			if c := errVal.Get("chunk"); c.Type() == js.TypeString && c.String() != "" {
				chunkErr.Chunk = c.String()
			}
			if exp := errVal.Get("expected"); exp.Type() == js.TypeString {
				chunkErr.Expected = exp.String()
			}
			if lat := errVal.Get("latest"); lat.Type() == js.TypeString {
				chunkErr.Latest = lat.String()
			}
			if st := errVal.Get("status"); st.Type() == js.TypeNumber {
				chunkErr.Status = st.Int()
			}
			return chunkErr
		}
	}
	return errors.New(msg)
}
