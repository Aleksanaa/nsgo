//go:build (android || nsgoandroidhost) && nsgo_nohost

package android

import "github.com/nsgo-dev/nsgo/internal/engine"

type embedHost struct{}

func newEmbedHost() *embedHost { return nil }

func (*surface) hostOptions() engine.HostOptions { return engine.HostOptions{} }

func (*surface) hostMessage(*reader) {}
