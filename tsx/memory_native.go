//go:build !js

package tsx

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/tsx/internal/js"
)

// memory is a native sandbox's budget, which moejs holds for the realm: it counts what the realm's JavaScript allocates and, past the budget, measures what it still keeps, stopping it once that does not fit either.
type memory struct{ limit int64 }

// limitMemory holds the sandbox's JavaScript to limit bytes. A call past it stops the runtime at its memory quota.
func (r *runtime) limitMemory(limit int64) {
	m := &memory{limit: limit}
	r.sandbox.memory = m
	js.SetMemoryLimit(r.vm, limit, func() error {
		err := &core.Error{Code: core.CodeQuotaExceeded, Resource: "memory",
			Message: fmt.Sprintf("tsx: the sandbox's quota of %d bytes of memory is used up", m.limit)}
		r.stop(err)
		return err
	})
}

func (r *runtime) encodeUTF8(v js.Value) js.Value {
	return r.vm.ToValue(r.vm.NewArrayBuffer([]byte(v.String())))
}
