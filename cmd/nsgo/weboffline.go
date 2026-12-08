package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
)

const offlineWorkerName = "nsgo-sw.js"

//go:embed web/offline.js
var offlineWorker []byte

type offlineFile struct {
	URL       string `json:"url"`
	Integrity string `json:"integrity"`
}

// writeOfflineWorker names a cache by its complete contents and the worker
// code. precacheNames are verified and cached during service worker install;
// runtimeNames are verified and cached in the same versioned cache on first
// fetch.
func writeOfflineWorker(dir string, precacheNames, runtimeNames []string) error {
	precacheNames = slices.Clone(precacheNames)
	slices.Sort(precacheNames)
	precacheNames = slices.Compact(precacheNames)

	precacheSet := make(map[string]bool, len(precacheNames))
	for _, name := range precacheNames {
		precacheSet[name] = true
	}
	filteredRuntime := make([]string, 0, len(runtimeNames))
	for _, name := range runtimeNames {
		if !precacheSet[name] {
			filteredRuntime = append(filteredRuntime, name)
		}
	}
	slices.Sort(filteredRuntime)
	filteredRuntime = slices.Compact(filteredRuntime)

	files, err := hashOfflineFiles(dir, precacheNames)
	if err != nil {
		return err
	}
	runtimeFiles, err := hashOfflineFiles(dir, filteredRuntime)
	if err != nil {
		return err
	}
	filesData, err := json.Marshal(files)
	if err != nil {
		return err
	}
	runtimeData, err := json.Marshal(runtimeFiles)
	if err != nil {
		return err
	}
	hash := sha256.New()
	hash.Write(filesData)
	hash.Write([]byte{'\n'})
	hash.Write(runtimeData)
	hash.Write(offlineWorker)
	source := fmt.Appendf(nil, "// Written by nsgo.\nconst version = %q;\nconst files = %s;\nconst runtime = %s;\n", hex.EncodeToString(hash.Sum(nil)), filesData, runtimeData)
	source = append(source, offlineWorker...)
	return os.WriteFile(filepath.Join(dir, offlineWorkerName), source, 0o644)
}

func hashOfflineFiles(dir string, names []string) ([]offlineFile, error) {
	files := make([]offlineFile, 0, len(names))
	for _, name := range names {
		f, err := os.Open(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			return nil, err
		}
		hash := sha256.New()
		_, err = io.Copy(hash, f)
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return nil, fmt.Errorf("hashing web file %s: %w", name, err)
		}
		u := url.URL{Path: "./" + name}
		files = append(files, offlineFile{
			URL:       u.EscapedPath(),
			Integrity: "sha256-" + base64.StdEncoding.EncodeToString(hash.Sum(nil)),
		})
	}
	return files, nil
}
