//go:build (android || nsgoandroidhost) && nsgo_noupdates

package android

func enableUpdateHTTP(*surface)     {}
func enableUpdateDownload(*surface) {}
