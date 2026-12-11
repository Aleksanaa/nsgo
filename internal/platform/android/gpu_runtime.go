//go:build android || nsgoandroidhost

package android

import (
	"context"
	"log"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

// SubmitGPU implements engine.Platform: compiles any shaderir pipelines in frame to GLSL ES 3.00 and streams compact binary extGPUFrame payloads over the pipe to GpuView.java on the shared GL thread without triggering a UI view-tree commit.
func (s *surface) SubmitGPU(frame driver.GPUFrame) {
	// The frame's data is serialized onto the pipe here, so its sender may reuse that memory once this returns (gpu.FrameFence), sent or not.
	if frame.OnComplete != nil {
		defer frame.OnComplete()
	}
	var directOps []driver.GPUResourceOp
	var fetchOps []driver.GPUResourceOp
	for _, op := range frame.Ops {
		if op.Kind == driver.GPUOpCreateTextureFromSource && op.TextureSource != nil {
			ts := op.TextureSource
			if len(ts.Source.Data) == 0 {
				if driver.HasSchemePrefix(ts.Source.URI, "asset") {
					var assetErr error
					if _, err := driver.ParseAssetURI(ts.Source.URI); err != nil {
						assetErr = err
					} else if check := driver.ImageSourceCheck(ts.Source); check != nil {
						assetErr = check(ts.Source.URI)
					}
					if assetErr != nil {
						if ts.RequestID != 0 {
							s.dispatchTo(frame.SurfaceID, driver.Event{
								Kind: driver.EventGPU,
								ID:   frame.ViewID,
								Data: &driver.GPUEvent{
									Kind:       driver.GPUEventTextureSource,
									Generation: frame.Generation,
									RequestID:  ts.RequestID,
									TextureID:  op.ID,
									ErrorCode:  driver.GPUErrorFailed,
									ImageError: driver.ImageNetwork,
									Message:    assetErr.Error(),
								},
							})
						}
						continue
					}
				} else {
					fetchOps = append(fetchOps, op)
					continue
				}
			}
		}
		directOps = append(directOps, op)
	}
	for _, op := range fetchOps {
		go s.fetchAndSubmitTextureSource(frame.SurfaceID, frame.ViewID, frame.Generation, op)
	}
	if len(directOps) == 0 && len(frame.Copies) == 0 && len(frame.Passes) == 0 && !frame.Present {
		return
	}
	frame.Ops = directOps
	s.sendGPUFrame(frame)
}

func (s *surface) sendGPUFrame(frame driver.GPUFrame) {
	for _, chunk := range splitGPUFrames(frame) {
		var payload writer
		if err := encodeGPUFrame(&payload, chunk); err != nil {
			log.Printf("nsgo: gpu: %v", err)
			s.reportGPUError(frame.SurfaceID, frame.ViewID, frame.Generation, driver.GPUErrorShaderCompile, err.Error())
			return
		}
		if err := s.sendExtended(extGPUFrame, func(w *writer) {
			w.buf = append(w.buf, payload.buf...)
		}); err != nil {
			log.Printf("nsgo: gpu: %v", err)
			s.reportGPUError(frame.SurfaceID, frame.ViewID, frame.Generation, driver.GPUErrorFailed, err.Error())
			return
		}
	}
}

func (s *surface) fetchAndSubmitTextureSource(surfaceID uint32, viewID driver.NodeID, gen uint32, op driver.GPUResourceOp) {
	ts := *op.TextureSource
	data, err := imageload.Load(context.Background(), ts.Source, nil)
	if err != nil {
		if ts.RequestID == 0 {
			return
		}
		imgErr := driver.ImageNetwork
		if strings.HasPrefix(ts.Source.URI, "data:") {
			imgErr = driver.ImageDecode
		}
		s.dispatchTo(surfaceID, driver.Event{
			Kind: driver.EventGPU,
			ID:   viewID,
			Data: &driver.GPUEvent{
				Kind:       driver.GPUEventTextureSource,
				Generation: gen,
				RequestID:  ts.RequestID,
				TextureID:  op.ID,
				ErrorCode:  driver.GPUErrorFailed,
				ImageError: imgErr,
				Message:    err.Error(),
			},
		})
		return
	}
	ts.Source = driver.ImageSource{Data: data}
	op.TextureSource = &ts
	s.sendGPUFrame(driver.GPUFrame{
		SurfaceID:  surfaceID,
		ViewID:     viewID,
		Generation: gen,
		Ops:        []driver.GPUResourceOp{op},
	})
}

func (s *surface) reportGPUError(surfaceID uint32, viewID driver.NodeID, gen uint32, code driver.GPUErrorCode, msg string) {
	ev := driver.Event{
		Kind: driver.EventGPU,
		ID:   viewID,
		Data: &driver.GPUEvent{
			Kind:       driver.GPUEventError,
			Generation: gen,
			ErrorCode:  code,
			Message:    msg,
		},
	}
	go s.dispatchTo(surfaceID, ev)
}

// gpuEvent delivers a msgGPUEvent from GpuView.java to its owning surface.
func (s *surface) gpuEvent(r *reader) {
	surfID, ev := readGPUEvent(r)
	if target := s.target(surfID); target != nil {
		target.Dispatch(ev)
	}
}
