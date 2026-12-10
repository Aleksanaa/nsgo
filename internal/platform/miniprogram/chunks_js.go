//go:build js && wasm && nsgominiprogram

package miniprogram

import (
	"context"
	"errors"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func init() {
	driver.ChunkHost = mpChunkLoader{}
}

type mpChunkLoader struct{}

func mpChunkBridge() js.Value {
	return js.Global().Get("nsgoMP")
}

func (mpChunkLoader) ChunkReady(name string) bool {
	bridge := mpChunkBridge()
	if bridge.Type() != js.TypeObject || bridge.Get("loadChunk").Type() != js.TypeFunction {
		return true
	}
	ready := bridge.Get("chunkReady")
	if ready.Type() != js.TypeFunction {
		return false
	}
	return ready.Invoke(name).Bool()
}

func (mpChunkLoader) LoadChunk(ctx context.Context, name string) error {
	bridge := mpChunkBridge()
	if bridge.Type() != js.TypeObject || bridge.Get("loadChunk").Type() != js.TypeFunction {
		return nil
	}
	done := make(chan error, 1)
	var cb js.Func
	cb = js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) > 0 && !args[0].IsNull() && !args[0].IsUndefined() && args[0].String() != "" {
			done <- errors.New(args[0].String())
		} else {
			done <- nil
		}
		return nil
	})
	bridge.Call("loadChunk", name, cb)
	select {
	case err := <-done:
		cb.Release()
		return err
	case <-ctx.Done():
		go func() {
			<-done
			cb.Release()
		}()
		return ctx.Err()
	}
}
