package android

import (
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestAndroidSharedEGLContextLossFanOut compiles and executes the real ShaderNode.java,
// GpuView.java, and Protocol.java against a strict EGL14/GLES30 test harness that enforces
// EGL display/surface lifetime rules (returning EGL_BAD_SURFACE for stale surfaces and
// flagging any surface left undestroyed across eglTerminate). It verifies that EGL_CONTEXT_LOST
// on one GpuView tears down all live GpuView and ShaderNode surfaces before eglTerminate,
// resets ShaderNode.programs / pictureSurface / emptyPicture / shared blitter state,
// notifies every sibling GpuView with EVENT_DEVICE_LOST -> EVENT_DEVICE_READY on the bumped
// shared context generation, and allows all views and ShaderNode to resume rendering cleanly.
func TestAndroidSharedEGLContextLossFanOut(t *testing.T) {
	javac, java := androidJDK(t)
	classes := t.TempDir()
	args := []string{
		"-d", classes,
		"java/dev/oneo/nsgo/ShaderNode.java",
		"java/dev/oneo/nsgo/GpuView.java",
		"java/dev/oneo/nsgo/Protocol.java",
	}
	if err := filepath.WalkDir("testdata/gpuloss", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.HasSuffix(path, ".java") {
			args = append(args, path)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(t.Context(), javac, args...).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	if out, err := exec.CommandContext(t.Context(), java, "-Xmx64m", "-cp", classes,
		"dev.oneo.nsgo.GpuContextLossCheck").CombinedOutput(); err != nil {
		t.Fatalf("GpuContextLossCheck: %v\n%s", err, out)
	}
}
