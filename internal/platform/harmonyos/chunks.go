//go:build js && wasm

package harmonyos

import (
	"context"
	"errors"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/wasmhost"
)

func init() {
	driver.ChunkHost = harmonyChunkLoader{}
}

type harmonyChunkLoader struct{}

func (harmonyChunkLoader) ChunkReady(name string) bool {
	if wasmhost.Field("loadChunk").Type() != js.TypeFunction {
		return true
	}
	ready := wasmhost.Field("chunkReady")
	if ready.Type() != js.TypeFunction {
		return false
	}
	return ready.Invoke(name).Bool()
}

func (harmonyChunkLoader) LoadChunk(ctx context.Context, name string) error {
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
		msg := "failed to load chunk " + name
		if len(args) > 0 && !args[0].IsNull() && !args[0].IsUndefined() {
			if m := args[0].Get("message"); m.Type() == js.TypeString && m.String() != "" {
				msg = m.String()
			} else {
				msg = args[0].String()
			}
		}
		done <- errors.New(msg)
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
