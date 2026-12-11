package harmony_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestSandboxFilesAtomicRenameContract checks that SandboxFiles.ets and
// boot.html support fileStorage.flush's temp-file write, fsync, close, and
// atomic rename over an existing storage.json.
func TestSandboxFilesAtomicRenameContract(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	sandboxETS := read(t, filepath.Join(root, "cmd", "nsgo", "harmony", "templates", "entry", "src", "main", "ets", "pages", "SandboxFiles.ets"))
	bootHTML := read(t, filepath.Join(root, "cmd", "nsgo", "harmony", "boot.html"))

	// SandboxFiles.ets must allow the target path to be missing or already
	// existing on rename (allowMissing=true, useRoot=false) and call renameSync
	// and fsyncSync.
	for _, want := range []string{
		"case 'rename':",
		"fs.renameSync(this.path(path, false, false), this.path(request.target ?? '', true, false));",
		"case 'fsync':",
		"fs.fsyncSync(this.fd(request));",
		"const name = this.path(path, (flags & fs.OpenMode.CREATE) !== 0);",
	} {
		if !strings.Contains(sandboxETS, want) {
			t.Errorf("SandboxFiles.ets missing expected contract line %q", want)
		}
	}

	// boot.html must expose nsgoSandboxPaths and wire fs.fsync and fs.rename.
	for _, want := range []string{
		"globalThis.nsgoSandboxPaths = paths;",
		"fsync: fdOp('fsync'),",
		"rename(from, to, callback)",
		"call('rename', { path: resolve(from), target: resolve(to) })",
	} {
		if !strings.Contains(bootHTML, want) {
			t.Errorf("boot.html missing expected contract line %q", want)
		}
	}

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not on PATH; skipping boot.html installSandbox runtime check")
	}

	// Extract installSandbox from boot.html and run two consecutive
	// open+write+fsync+close+rename cycles over storage.json against a JS host
	// that mirrors SandboxFiles.ets's path validation and POSIX operations.
	start := strings.Index(bootHTML, "function installSandbox(go)")
	end := strings.Index(bootHTML, "// The engine's module")
	if start < 0 || end <= start {
		t.Fatal("could not locate installSandbox in boot.html")
	}
	installSandboxJS := bootHTML[start:end]

	dir := t.TempDir()
	script := `
const nodeFs = require('fs');
const nodePath = require('path');
const assert = require('assert');

const root = process.argv[1];
const dataDir = nodePath.join(root, 'files');
const cacheDir = nodePath.join(root, 'cache');
const tempDir = nodePath.join(root, 'temp');
nodeFs.mkdirSync(dataDir, { recursive: true });
nodeFs.mkdirSync(cacheDir, { recursive: true });
nodeFs.mkdirSync(tempDir, { recursive: true });

// Mirror SandboxFiles.ets's path() and run() semantics.
const roots = [dataDir, cacheDir, tempDir];
const openFiles = new Map();
let nextFd = 3;
function checkPath(p, allowMissing = false, useRoot = true) {
  const r = roots.find(d => p === d || p.startsWith(d + '/'));
  if (!r || p.includes('\0') || (!useRoot && p === r)) throw Object.assign(new Error('EACCES'), { code: 'EACCES' });
  if (p === r) return p;
  const parts = p.substring(r.length + 1).split('/');
  let cur = r;
  for (let i = 0; i < parts.length; i++) {
    const name = parts[i];
    if (!name || name === '.' || name === '..') throw Object.assign(new Error('EACCES'), { code: 'EACCES' });
    cur += '/' + name;
    try {
      if (nodeFs.lstatSync(cur).isSymbolicLink()) throw Object.assign(new Error('ELOOP'), { code: 'ELOOP' });
    } catch (e) {
      if (!allowMissing || i !== parts.length - 1 || e.code !== 'ENOENT') throw e;
    }
  }
  return cur;
}

let fsyncCount = 0;
let renameCount = 0;
globalThis.nsgoHarmony = {
  sandbox(op, raw) {
    try {
      const req = JSON.parse(raw);
      let val = null;
      switch (op) {
        case 'paths':
          val = { data: dataDir, cache: cacheDir, temp: tempDir };
          break;
        case 'open': {
          const flags = req.flags || 0;
          const create = (flags & 0o100) !== 0;
          const name = checkPath(req.path || '', create);
          // Translate boot.html's Linux/OpenHarmony open flags to the host OS's Node constants.
          let hostFlags = 0;
          if (flags & 1) hostFlags |= nodeFs.constants.O_WRONLY;
          if (flags & 2) hostFlags |= nodeFs.constants.O_RDWR;
          if (flags & 0o100) hostFlags |= nodeFs.constants.O_CREAT;
          if (flags & 0o200) hostFlags |= nodeFs.constants.O_EXCL;
          if (flags & 0o1000) hostFlags |= nodeFs.constants.O_TRUNC;
          if (flags & 0o2000) hostFlags |= nodeFs.constants.O_APPEND;
          const fd = nodeFs.openSync(name, hostFlags, req.mode || 0o666);
          const h = nextFd++;
          openFiles.set(h, fd);
          val = h;
          break;
        }
        case 'write': {
          const fd = openFiles.get(req.fd);
          const buf = Buffer.from(req.data || '', 'base64');
          val = req.position == null ? nodeFs.writeSync(fd, buf, 0, buf.length) : nodeFs.writeSync(fd, buf, 0, buf.length, req.position);
          break;
        }
        case 'fsync':
          nodeFs.fsyncSync(openFiles.get(req.fd));
          fsyncCount++;
          break;
        case 'close': {
          const fd = openFiles.get(req.fd);
          openFiles.delete(req.fd);
          nodeFs.closeSync(fd);
          break;
        }
        case 'rename':
          nodeFs.renameSync(checkPath(req.path || '', false, false), checkPath(req.target || '', true, false));
          renameCount++;
          break;
        default:
          throw Object.assign(new Error('ENOSYS'), { code: 'ENOSYS' });
      }
      return JSON.stringify({ value: val });
    } catch (e) {
      return JSON.stringify({ error: e.code || 'EIO' });
    }
  }
};

globalThis.path = {};
globalThis.process = globalThis.process || {};
globalThis.fs = { write() {} };

` + installSandboxJS + `

const go = { env: {} };
installSandbox(go);
assert.strictEqual(globalThis.nsgoSandboxPaths.data, dataDir);

function atomicWrite(content) {
  const tmp = dataDir + '/storage.json.tmp';
  const dst = dataDir + '/storage.json';
  const flags = globalThis.fs.constants.O_RDWR | globalThis.fs.constants.O_CREAT | globalThis.fs.constants.O_TRUNC;
  let fd;
  globalThis.fs.open(tmp, flags, 0o666, (err, h) => { assert.ifError(err); fd = h; });
  const bytes = Buffer.from(content, 'utf8');
  globalThis.fs.write(fd, bytes, 0, bytes.length, null, (err, n) => { assert.ifError(err); assert.strictEqual(n, bytes.length); });
  globalThis.fs.fsync(fd, err => { assert.ifError(err); });
  globalThis.fs.close(fd, err => { assert.ifError(err); });
  globalThis.fs.rename(tmp, dst, err => { assert.ifError(err); });
}

atomicWrite('{"theme":"light"}');
atomicWrite('{"theme":"dark","count":"2"}');

assert.strictEqual(fsyncCount, 2);
assert.strictEqual(renameCount, 2);
assert.strictEqual(nodeFs.readFileSync(nodePath.join(dataDir, 'storage.json'), 'utf8'), '{"theme":"dark","count":"2"}');
assert.strictEqual(nodeFs.existsSync(nodePath.join(dataDir, 'storage.json.tmp')), false);
`
	cmd := exec.Command(node, "-e", script, dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("boot.html installSandbox atomic rename check failed: %v\n%s", err, out)
	}
}
