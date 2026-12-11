//go:build darwin

package apple

import (
	"math"
	"math/bits"
	"structs"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	mtlCounterSamplingPointAtStageBoundary = 0
	mtlCounterErrorValue                   = ^uint64(0)
	mtlStorageModeShared                   = 0
	mtlTimestampSamplesPerPass             = 4
	mtlMaxPooledSampleBuffers              = 8
)

type nsRange struct {
	_        structs.HostLayout
	Location uint
	Length   uint
}

type metalSampleBuf struct {
	buf      objc.ID
	capacity int
}

type gpuTimedPass struct {
	label     string
	passIndex int
	queryID   driver.GPUID
	base      int
}

var (
	metalTimestampMu         sync.Mutex
	metalTimestampDev        objc.ID
	metalTimestampGen        uint64
	metalTimestampProbed     bool
	metalTimestampCounterObj objc.ID
)

func resetMetalTimestampCache() {
	metalTimestampMu.Lock()
	old := metalTimestampCounterObj
	metalTimestampCounterObj = 0
	metalTimestampDev = 0
	metalTimestampGen = 0
	metalTimestampProbed = false
	metalTimestampMu.Unlock()
	if old != 0 {
		old.Send(selRelease)
	}
}

// metalTimestampCounterSetFor probes dev for stage-boundary timestamp counter sampling and returns a retained MTLCounterSet, or 0 if unsupported.
func metalTimestampCounterSetFor(dev objc.ID, devGen uint64) objc.ID {
	if dev == 0 {
		return 0
	}
	metalTimestampMu.Lock()
	if metalTimestampProbed && metalTimestampDev == dev && metalTimestampGen == devGen {
		cs := metalTimestampCounterObj
		if cs != 0 {
			cs.Send(selRetain)
		}
		metalTimestampMu.Unlock()
		return cs
	}
	metalTimestampMu.Unlock()

	var probed objc.ID
	WithPool(func() {
		if !objc.Send[bool](dev, sel("respondsToSelector:"), sel("supportsCounterSampling:")) ||
			!objc.Send[bool](dev, sel("respondsToSelector:"), sel("counterSets")) ||
			!objc.Send[bool](dev, sel("respondsToSelector:"), sel("newCounterSampleBufferWithDescriptor:error:")) ||
			!objc.Send[bool](dev, sel("respondsToSelector:"), sel("sampleTimestamps:gpuTimestamp:")) {
			return
		}
		if !objc.Send[bool](dev, sel("supportsCounterSampling:"), uint(mtlCounterSamplingPointAtStageBoundary)) {
			return
		}
		sets := dev.Send(sel("counterSets"))
		if sets == 0 {
			return
		}
		var found objc.ID
		n := uint(sets.Send(sel("count")))
		for i := range n {
			cs := sets.Send(sel("objectAtIndex:"), i)
			if cs != 0 && GoString(cs.Send(sel("name"))) == "timestamp" {
				found = cs
				break
			}
		}
		if found == 0 {
			return
		}
		// Verify the device can actually allocate a shared sample buffer; some virtualized or simulator GPUs advertise the counter set but fail allocation.
		probe := newMetalTimestampBufferFor(dev, found, mtlTimestampSamplesPerPass)
		if probe == 0 {
			return
		}
		probe.Send(selRelease)
		found.Send(selRetain)
		probed = found
	})

	metalTimestampMu.Lock()
	if metalTimestampProbed && metalTimestampDev == dev && metalTimestampGen == devGen {
		cs := metalTimestampCounterObj
		if cs != 0 {
			cs.Send(selRetain)
		}
		metalTimestampMu.Unlock()
		if probed != 0 {
			probed.Send(selRelease)
		}
		return cs
	}
	old := metalTimestampCounterObj
	metalTimestampCounterObj = probed
	metalTimestampDev = dev
	metalTimestampGen = devGen
	metalTimestampProbed = true
	if probed != 0 {
		probed.Send(selRetain)
	}
	metalTimestampMu.Unlock()
	if old != 0 {
		old.Send(selRelease)
	}
	return probed
}

func newMetalTimestampBufferFor(dev, counterSet objc.ID, count int) objc.ID {
	if dev == 0 || counterSet == 0 || count <= 0 {
		return 0
	}
	d := objc.ID(Class("MTLCounterSampleBufferDescriptor")).Send(selNew)
	defer d.Send(selRelease)
	d.Send(sel("setCounterSet:"), counterSet)
	d.Send(sel("setStorageMode:"), uint(mtlStorageModeShared))
	d.Send(sel("setSampleCount:"), uint(count))
	var errObj objc.ID
	return dev.Send(sel("newCounterSampleBufferWithDescriptor:error:"), d, unsafe.Pointer(&errObj))
}

func sampleMetalTimestamps() (cpuNS, gpuTicks uint64) {
	dev, _ := retainMetalDevice()
	if dev == 0 {
		return 0, 0
	}
	defer dev.Send(selRelease)
	return sampleMetalTimestampsFor(dev)
}

func sampleMetalTimestampsFor(dev objc.ID) (cpuNS, gpuTicks uint64) {
	if dev == 0 {
		return 0, 0
	}
	dev.Send(sel("sampleTimestamps:gpuTimestamp:"), unsafe.Pointer(&cpuNS), unsafe.Pointer(&gpuTicks))
	return cpuNS, gpuTicks
}

func (r *gpuRender) acquireSampleBuffer(needed int) metalSampleBuf {
	if r.timestampCounterSet == 0 || needed <= 0 {
		return metalSampleBuf{}
	}
	r.samplePoolMu.Lock()
	bestIdx := -1
	for i, sb := range r.samplePool {
		if sb.capacity >= needed && (bestIdx == -1 || sb.capacity < r.samplePool[bestIdx].capacity) {
			bestIdx = i
		}
	}
	if bestIdx >= 0 {
		sb := r.samplePool[bestIdx]
		last := len(r.samplePool) - 1
		r.samplePool[bestIdx] = r.samplePool[last]
		r.samplePool = r.samplePool[:last]
		r.samplePoolMu.Unlock()
		return sb
	}
	r.samplePoolMu.Unlock()

	capCount := max(needed, 16)
	if rem := capCount % 16; rem != 0 {
		capCount += 16 - rem
	}
	buf := newMetalTimestampBufferFor(r.device, r.timestampCounterSet, capCount)
	if buf == 0 {
		return metalSampleBuf{}
	}
	return metalSampleBuf{buf: buf, capacity: capCount}
}

func (r *gpuRender) releaseSampleBuffer(sb metalSampleBuf) {
	if sb.buf == 0 {
		return
	}
	r.samplePoolMu.Lock()
	if r.samplePoolClosed || len(r.samplePool) >= mtlMaxPooledSampleBuffers {
		r.samplePoolMu.Unlock()
		sb.buf.Send(selRelease)
		return
	}
	r.samplePool = append(r.samplePool, sb)
	r.samplePoolMu.Unlock()
}

func (r *gpuRender) drainSamplePool() {
	r.samplePoolMu.Lock()
	pool := r.samplePool
	r.samplePool = nil
	r.samplePoolMu.Unlock()
	for _, sb := range pool {
		sb.buf.Send(selRelease)
	}
}

func (r *gpuRender) closeSamplePool() {
	r.samplePoolMu.Lock()
	r.samplePoolClosed = true
	pool := r.samplePool
	r.samplePool = nil
	r.samplePoolMu.Unlock()
	for _, sb := range pool {
		sb.buf.Send(selRelease)
	}
}

// resolveMetalPassTimings reads resolved MTLCounterResultTimestamp entries from sb and converts each pass's GPU timestamp delta to time.Duration using the (baseCPU, baseGPU) -> (nowCPU, nowGPU) calibration window.
func resolveMetalPassTimings(sb metalSampleBuf, passes []gpuTimedPass, baseCPU, baseGPU, nowCPU, nowGPU uint64) []driver.GPUPassTiming {
	if sb.buf == 0 || len(passes) == 0 {
		return nil
	}
	totalSamples := len(passes) * mtlTimestampSamplesPerPass
	data := sb.buf.Send(sel("resolveCounterRange:"), nsRange{Location: 0, Length: uint(totalSamples)})
	if data == 0 {
		return nil
	}
	byteLen := uint(data.Send(sel("length")))
	if byteLen < uint(totalSamples)*8 {
		return nil
	}
	ptr := objc.Send[unsafe.Pointer](data, sel("bytes"))
	if ptr == nil {
		return nil
	}
	raw := unsafe.Slice((*uint64)(ptr), totalSamples)
	var cpuSpan, gpuSpan uint64
	if nowCPU > baseCPU && nowGPU > baseGPU {
		cpuSpan = nowCPU - baseCPU
		gpuSpan = nowGPU - baseGPU
	}
	out := make([]driver.GPUPassTiming, len(passes))
	for i, tp := range passes {
		var s [mtlTimestampSamplesPerPass]uint64
		copy(s[:], raw[tp.base:tp.base+mtlTimestampSamplesPerPass])
		out[i] = driver.GPUPassTiming{
			Label:     tp.label,
			PassIndex: tp.passIndex,
			QueryID:   tp.queryID,
			Duration:  metalPassDuration(s, cpuSpan, gpuSpan),
		}
	}
	return out
}

// metalPassDuration converts one render pass's four stage-boundary GPU timestamps [startVertex, endVertex, startFragment, endFragment] into a CPU duration using the calibration spans.
func metalPassDuration(samples [mtlTimestampSamplesPerPass]uint64, cpuSpanNS, gpuSpanTicks uint64) time.Duration {
	valid := func(v uint64) bool { return v != 0 && v != mtlCounterErrorValue }
	var start, end uint64
	hasStart, hasEnd := false, false
	for _, v := range [2]uint64{samples[0], samples[2]} {
		if valid(v) && (!hasStart || v < start) {
			start, hasStart = v, true
		}
	}
	for _, v := range [2]uint64{samples[1], samples[3]} {
		if valid(v) && (!hasEnd || v > end) {
			end, hasEnd = v, true
		}
	}
	if !hasStart || !hasEnd || end <= start {
		return 0
	}
	return scaleGPUTicksToDuration(end-start, cpuSpanNS, gpuSpanTicks)
}

func scaleGPUTicksToDuration(deltaTicks, cpuSpanNS, gpuSpanTicks uint64) time.Duration {
	if deltaTicks == 0 {
		return 0
	}
	if cpuSpanNS > 0 && gpuSpanTicks > 0 {
		hi, lo := bits.Mul64(deltaTicks, cpuSpanNS)
		if hi >= gpuSpanTicks {
			return time.Duration(math.MaxInt64)
		}
		ns, _ := bits.Div64(hi, lo, gpuSpanTicks)
		if ns == 0 {
			ns = 1
		}
		return time.Duration(min(ns, math.MaxInt64))
	}
	return time.Duration(min(deltaTicks, math.MaxInt64))
}
