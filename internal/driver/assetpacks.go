package driver

import (
	"context"
	"io"
)

// AssetPackHost holds the platform's store asset-pack provider (implementing
// AssetPackProvider). Only core's AssetPackReady and OpenAssetPackFile
// type-assert it, so apps that never open store asset packs leave Android's
// archive/zip reader and iOS's BackgroundAssets bridge unlinked.
var AssetPackHost any

// AssetPackProvider is implemented by platforms that serve store asset packs.
type AssetPackProvider interface {
	AssetPackReady(context.Context, string) (bool, error)
	OpenAssetPackFile(string, string) (io.ReadCloser, error)
}
