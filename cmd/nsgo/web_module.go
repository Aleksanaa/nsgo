package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/andybalholm/brotli"
)

type wasmEncoding struct {
	name, extension string
	compress        func(io.Writer) io.WriteCloser
}

var (
	wasmBrotliLevel = 9
	wasmGzipLevel   = gzip.BestCompression
)

// Prefer Brotli when the browser accepts both at the same weight.
var wasmEncodings = [...]wasmEncoding{
	{"br", ".br", func(w io.Writer) io.WriteCloser { return brotli.NewWriterLevel(w, wasmBrotliLevel) }},
	{"gzip", ".gz", func(w io.Writer) io.WriteCloser {
		gw, _ := gzip.NewWriterLevel(w, wasmGzipLevel)
		return gw
	}},
}

// wasmCopies names the client-decoded compressed module files written beside
// the plain wasm for static hosts that do not negotiate Content-Encoding.
type wasmCopies struct {
	gzipPath   string
	gzipSize   int64
	brotliPath string
	brotliSize int64
}

// writeWebWasmCopies leaves smaller representations beside the original
// module: .br and .gz for servers that negotiate content encoding, and
// .gzip or .brotli for static hosts where the loader decodes the response.
func writeWebWasmCopies(path string, data []byte, compress string) (wasmCopies, error) {
	var copies wasmCopies
	base := filepath.Base(path)
	for _, encoding := range wasmEncodings {
		var out bytes.Buffer
		writer := encoding.compress(&out)
		_, err := writer.Write(data)
		if err := errors.Join(err, writer.Close()); err != nil {
			return wasmCopies{}, err
		}
		if out.Len() >= len(data) {
			continue
		}
		compressed := out.Bytes()
		if err := os.WriteFile(path+encoding.extension, compressed, 0o644); err != nil {
			return wasmCopies{}, err
		}
		switch {
		case encoding.name == "gzip" && (compress == "" || compress == "gzip"):
			if err := os.WriteFile(path+".gzip", compressed, 0o644); err != nil {
				return wasmCopies{}, err
			}
			copies.gzipPath = base + ".gzip"
			copies.gzipSize = int64(len(compressed))
		case encoding.name == "br" && compress == "brotli":
			if err := os.WriteFile(path+".brotli", compressed, 0o644); err != nil {
				return wasmCopies{}, err
			}
			copies.brotliPath = base + ".brotli"
			copies.brotliSize = int64(len(compressed))
		}
	}
	return copies, nil
}

// webFiles negotiates encoded modules and data chunks from the release
// manifest and leaves other files to http.FileServer.
func webFiles(dir string) http.Handler {
	root := http.Dir(dir)
	files := http.FileServer(root)
	var config webApp
	if data, err := os.ReadFile(dir + "/nsgo.json"); err == nil {
		_ = json.Unmarshal(data, &config)
	}
	var chunkFiles map[string]struct{}
	if chunks := config.WasmChunks; config.Release && chunks != nil {
		chunkFiles = make(map[string]struct{}, len(chunks.Boot)+len(chunks.Lazy)+len(chunks.Data))
		for _, chunk := range chunks.Boot {
			chunkFiles[chunk.Wasm] = struct{}{}
		}
		for _, chunk := range chunks.Lazy {
			chunkFiles[chunk.Wasm] = struct{}{}
		}
		for _, chunk := range chunks.Data {
			chunkFiles[chunk.File] = struct{}{}
		}
	}
	base := config.Base
	if parsed, err := url.Parse(base); err == nil {
		base = parsed.Path
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if base != "" && base != "/" && strings.HasPrefix(r.URL.Path, base) {
			clone := r.Clone(r.Context())
			u := *r.URL
			u.Path, u.RawPath = "/"+strings.TrimPrefix(r.URL.Path, base), ""
			clone.URL = &u
			r = clone
		}
		if (r.Method == http.MethodGet || r.Method == http.MethodHead) && strings.Contains(r.Header.Get("Accept"), "text/html") {
			f, err := root.Open(r.URL.Path)
			if err == nil {
				f.Close()
			} else if os.IsNotExist(err) {
				f, err = root.Open("index.html")
				if err == nil {
					defer f.Close()
					if stat, err := f.Stat(); err == nil {
						w.Header().Set("Content-Type", "text/html; charset=utf-8")
						http.ServeContent(w, r, "index.html", stat.ModTime(), f)
						return
					}
				}
			}
		}
		path := strings.TrimPrefix(r.URL.Path, "/")
		_, chunk := chunkFiles[path]
		if config.Release && (path == config.Wasm || chunk) && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			w.Header().Add("Vary", "Accept-Encoding")
			if serveEncodedWasm(w, r, root) {
				return
			}
		}
		files.ServeHTTP(w, r)
	})
}

func serveEncodedWasm(w http.ResponseWriter, r *http.Request, root http.Dir) bool {
	weights := encodingWeights(strings.Join(r.Header.Values("Accept-Encoding"), ","))
	weight := func(name string) float64 {
		if q, ok := weights[name]; ok {
			return q
		}
		return weights["*"]
	}
	choices := wasmEncodings
	if weight(choices[1].name) > weight(choices[0].name) {
		choices[0], choices[1] = choices[1], choices[0]
	}
	for _, encoding := range choices {
		if q := weight(encoding.name); q <= 0 || q < weights["identity"] {
			continue
		}
		file, err := root.Open(r.URL.Path + encoding.extension)
		if err != nil {
			continue
		}
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			file.Close()
			continue
		}
		w.Header().Set("Content-Type", "application/wasm")
		w.Header().Set("Content-Encoding", encoding.name)
		w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
		http.ServeContent(w, r, r.URL.Path, info.ModTime(), file)
		file.Close()
		return true
	}
	return false
}

func encodingWeights(header string) map[string]float64 {
	weights := map[string]float64{}
	for value := range strings.SplitSeq(header, ",") {
		name, parameter, _ := strings.Cut(value, ";")
		name = strings.ToLower(strings.TrimSpace(name))
		q := float64(1)
		if parameter = strings.TrimSpace(parameter); parameter != "" {
			value, _ := strings.CutPrefix(parameter, "q=")
			parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
			q = 0
			if err == nil && parsed >= 0 && parsed <= 1 {
				q = parsed
			}
		}
		weights[name] = q
	}
	return weights
}
