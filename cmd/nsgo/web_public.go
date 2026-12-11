package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func (p *project) webPublicName() string {
	if p.Web.Public == "" {
		return "public"
	}
	return filepath.Clean(p.Web.Public)
}

// checkWebPublicOutput keeps build cleanup from removing public inputs and
// prevents generated output from being picked up as public input.
func (p *project) checkWebPublicOutput() error {
	contains := func(dir, file string) bool {
		if rel, err := filepath.Rel(dir, file); err == nil && filepath.IsLocal(rel) {
			return true
		}
		// Also recognize directory aliases, such as build.output through a
		// symlink or a different spelling on a case-insensitive filesystem.
		info, err := os.Stat(dir)
		if err != nil {
			return false
		}
		for at := file; ; at = filepath.Dir(at) {
			if other, err := os.Stat(at); err == nil && os.SameFile(info, other) {
				return true
			}
			if filepath.Dir(at) == at {
				return false
			}
		}
	}
	name := p.webPublicName()
	source := filepath.Join(p.Dir, name)
	if contains(p.Build.Output, source) || contains(source, p.Build.Output) {
		return fmt.Errorf("web.public %q must not overlap build.output %q", name, p.Build.Output)
	}
	return nil
}

// openWebPublic opens each source component without accepting symlinks. A
// missing default directory (unlike a missing explicit one) is not an error.
func (p *project) openWebPublic() (*os.Root, error) {
	root, err := os.OpenRoot(p.Dir)
	if err != nil {
		return nil, err
	}
	name := p.webPublicName()
	if p.Web.Public == "" {
		info, err := root.Lstat(name)
		if errors.Is(err, fs.ErrNotExist) || err == nil && info.Mode().IsRegular() {
			root.Close()
			return nil, nil
		}
		if err != nil {
			root.Close()
			return nil, err
		}
	}
	var prefix string
	for part := range strings.SplitSeq(filepath.ToSlash(name), "/") {
		prefix = filepath.Join(prefix, part)
		next, err := openResourceDir(root, part, prefix)
		root.Close()
		if err != nil {
			return nil, err
		}
		root = next
	}
	return root, nil
}

func copyWebPublic(p *project, dir string) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("web.public %q: %w", p.webPublicName(), err)
		}
	}()
	src, err := p.openWebPublic()
	if err != nil || src == nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer dst.Close()

	// Check the completed site before copying anything. Directories can be
	// shared, but a file cannot replace either kind of entry.
	var files []string
	if err := fs.WalkDir(src.FS(), ".", func(rel string, d fs.DirEntry, err error) error {
		if err != nil || rel == "." {
			return err
		}
		if rel == "_nsgo" {
			return fmt.Errorf("%q is reserved for the dev server", rel)
		}
		if !d.IsDir() && !d.Type().IsRegular() {
			return fmt.Errorf("%q must be a regular file or directory (no symlinks or special files)", rel)
		}
		name, err := filepath.Localize(rel)
		if err != nil {
			return err
		}
		info, err := dst.Lstat(name)
		switch {
		case err == nil && !(info.IsDir() && d.IsDir()):
			return fmt.Errorf("%q conflicts with generated web output", rel)
		case err != nil && !errors.Is(err, fs.ErrNotExist):
			return err
		}
		if !d.IsDir() {
			files = append(files, name)
		}
		return nil
	}); err != nil {
		return err
	}
	for _, name := range files {
		if err := dst.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return err
		}
		if err := visitResourceFile(src, name, name, func(in *os.File, _ fs.FileInfo) error {
			out, err := dst.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
			if err != nil {
				return err
			}
			_, err = io.Copy(out, in)
			return errors.Join(err, out.Close())
		}); err != nil {
			return err
		}
	}
	return nil
}

func webPublicFingerprint(p *project) string {
	root, err := p.openWebPublic()
	if err != nil {
		return err.Error()
	}
	if root == nil {
		return ""
	}
	defer root.Close()
	var b strings.Builder
	if err := fs.WalkDir(root.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err == nil {
			fmt.Fprintf(&b, "%q %d %d %d\n", name, info.Mode(), info.Size(), info.ModTime().UnixNano())
		}
		return err
	}); err != nil {
		fmt.Fprintln(&b, err)
	}
	return b.String()
}

func webDevWatch(p *project) string {
	return webPublicFingerprint(p) + desktopResourcesInputs(p)
}

func webPublicFileSet(p *project) map[string]bool {
	set := map[string]bool{}
	root, err := p.openWebPublic()
	if err != nil || root == nil {
		return set
	}
	defer root.Close()
	_ = fs.WalkDir(root.FS(), ".", func(rel string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || rel == "." {
			return nil
		}
		set[filepath.ToSlash(rel)] = true
		return nil
	})
	return set
}

func webGeneratedFiles(dir string, p *project) []string {
	skip := webPublicFileSet(p)
	for _, rel := range desktopResourcesList(p) {
		skip[rel] = true
	}
	var out []string
	_ = filepath.WalkDir(dir, func(fp string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, fp)
		if err != nil {
			return nil
		}
		slashRel := filepath.ToSlash(rel)
		if !skip[slashRel] {
			out = append(out, slashRel)
		}
		return nil
	})
	return out
}

// Build each dev site in a fresh directory: a failed rebuild leaves the current
// site intact, removing or moving a public/resource file drops its old URL, and
// asset-only edits reuse the compiled Wasm and generated loader without
// recompiling Go.
func webDevBuildSession(opts devOptions) session {
	var (
		current        string
		lastGoFP       string
		lastDevEnv     string
		generatedFiles []string
	)
	return session{
		watch: webDevWatch,
		build: func(ctx context.Context, p *project) error {
			// The browser uses dev.env's addresses without rewriting them.
			p.devEnv = devEnvQuery(opts.server.appEnvironment(), "")
			dir, err := os.MkdirTemp("", "nsgo-dev-web-")
			if err != nil {
				return err
			}
			if current != "" && p.devGoFingerprint != "" && p.devGoFingerprint == lastGoFP && p.devEnv == lastDevEnv && len(generatedFiles) > 0 {
				stage(ctx, "syncing web assets")
				copied := true
				for _, rel := range generatedFiles {
					if err := copyOrHardlinkFile(filepath.Join(current, filepath.FromSlash(rel)), filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
						copied = false
						break
					}
				}
				if copied {
					if err := copyResources(p, dir); err != nil {
						os.RemoveAll(dir)
						return err
					}
					if err := copyWebPublic(p, dir); err != nil {
						os.RemoveAll(dir)
						return err
					}
					opts.server.serve(dir)
					os.RemoveAll(current)
					current = dir
					p.devBuildMode = "assets-only"
					return nil
				}
				os.RemoveAll(dir)
				dir, err = os.MkdirTemp("", "nsgo-dev-web-")
				if err != nil {
					return err
				}
			}
			if err := buildWeb(ctx, p, dir, true); err != nil {
				os.RemoveAll(dir)
				return err
			}
			generatedFiles = webGeneratedFiles(dir, p)
			lastGoFP = p.devGoFingerprint
			lastDevEnv = p.devEnv
			p.devBuildMode = "full"
			opts.server.serve(dir)
			os.RemoveAll(current)
			current = dir
			return nil
		},
		close: func() {
			opts.server.serve("")
			os.RemoveAll(current)
		},
	}
}
