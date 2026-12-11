package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestWebLoaderUnmountLifecycle runs the real nsgo.js loader across repeated
// mount/unmount cycles, double unmount, pre-boot unmount, failed mount cleanup,
// and standalone launch-screen cancellation, verifying zero leaked globals,
// realm iframes, timers, or post-unmount callbacks.
func TestWebLoaderUnmountLifecycle(t *testing.T) {
	jsBin := findJSRuntime(t)

	workDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(workDir, "nsgo.mjs"), loaderJS, 0o644); err != nil {
		t.Fatal(err)
	}
	prebootHost := `export function createHost(player) {
  player.unmount();
  return { call() { return null; } };
}
`
	if err := os.WriteFile(filepath.Join(workDir, "preboot-host.mjs"), []byte(prebootHost), 0o644); err != nil {
		t.Fatal(err)
	}

	harness := `
import assert from "node:assert/strict";
import path from "node:path";
import { pathToFileURL } from "node:url";

const workDir = process.argv[2];
const { mount } = await import(pathToFileURL(path.join(workDir, "nsgo.mjs")).href);

const minimalWasm = new Uint8Array([
  0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00,
]);

// Track active timers so we can verify zero leaked timers after unmount.
const activeTimers = new Set();
const realSetTimeout = globalThis.setTimeout;
const realClearTimeout = globalThis.clearTimeout;
const realSetInterval = globalThis.setInterval;
const realClearInterval = globalThis.clearInterval;
let nextTimerId = 1;
const timerHandles = new Map();

globalThis.setTimeout = (fn, ms, ...args) => {
  const id = nextTimerId++;
  activeTimers.add(id);
  const handle = realSetTimeout(() => {
    activeTimers.delete(id);
    timerHandles.delete(id);
    fn(...args);
  }, ms);
  timerHandles.set(id, { kind: "timeout", handle });
  return id;
};
globalThis.clearTimeout = (id) => {
  const entry = timerHandles.get(id);
  if (entry) {
    realClearTimeout(entry.handle);
    timerHandles.delete(id);
    activeTimers.delete(id);
  }
};
globalThis.setInterval = (fn, ms, ...args) => {
  const id = nextTimerId++;
  activeTimers.add(id);
  const handle = realSetInterval(() => fn(...args), ms);
  timerHandles.set(id, { kind: "interval", handle });
  return id;
};
globalThis.clearInterval = (id) => {
  const entry = timerHandles.get(id);
  if (entry) {
    realClearInterval(entry.handle);
    timerHandles.delete(id);
    activeTimers.delete(id);
  }
};

function makeClassList() {
  const set = new Set();
  return {
    add(name) { set.add(name); },
    contains(name) { return set.has(name); },
  };
}

function makeElement(tag) {
  const listeners = new Map();
  const el = {
    tagName: tag.toUpperCase(),
    dataset: {},
    style: {},
    classList: makeClassList(),
    parent: null,
    children: [],
    setAttribute() {},
    addEventListener(name, fn) {
      let set = listeners.get(name);
      if (!set) { set = new Set(); listeners.set(name, set); }
      set.add(fn);
    },
    removeEventListener(name, fn) {
      listeners.get(name)?.delete(fn);
    },
    listenerCount(name) {
      return listeners.get(name)?.size ?? 0;
    },
    append(child) {
      child.parent = el;
      el.children.push(child);
    },
    remove() {
      if (el.parent) {
        const i = el.parent.children.indexOf(el);
        if (i >= 0) el.parent.children.splice(i, 1);
        el.parent = null;
      }
    },
    querySelector() { return null; },
  };
  return el;
}

const docEl = makeElement("html");
const bodyEl = makeElement("body");
let launchEl = null;

globalThis.matchMedia = () => ({ matches: false });
globalThis.location = { search: "" };
globalThis.document = {
  baseURI: "https://example.com/app/",
  documentElement: docEl,
  body: bodyEl,
  querySelector(sel) {
    if (sel === "body > .nsgo-launch") return launchEl;
    return null;
  },
  createElement(tag) {
    const el = makeElement(tag);
    if (tag === "iframe") {
      const head = {
        append(script) {
          // Resolve realm scripts synchronously on next microtask.
          Promise.resolve().then(() => script.onload?.());
        },
      };
      el.contentWindow = {
        document: {
          head,
          createElement(t) { return { tagName: t.toUpperCase() }; },
        },
      };
      el.contentDocument = { URL: "" };
    }
    return el;
  },
};

const nsgoGlobals = () =>
  Object.keys(globalThis).filter(
    (k) => k.startsWith("nsgoHost") || k.startsWith("nsgoWasm") || k.startsWith("nsgoRealm"),
  );

// Track callbacks registered by simulated Go instances.
let goStarts = 0;
let unmountCalls = 0;
let postUnmountCallbacks = 0;
let lastHostKey = "";
let lastWasmKey = "";
let lastHostUnmounted = false;

globalThis.Go = class {
  argv = [];
  env = {};
  importObject = {};
  run() {
    goStarts++;
    const hostKey = this.env.NSGO_HOST;
    const wasmKey = this.env.NSGO_WASM;
    lastHostKey = hostKey ?? "";
    lastWasmKey = wasmKey ?? "";
    let closed = false;
    let resolveRun;
    const done = new Promise((r) => { resolveRun = r; });
    const stop = () => {
      if (closed) return;
      closed = true;
      unmountCalls++;
      resolveRun();
    };
    if (hostKey && globalThis[hostKey]) {
      const bridge = globalThis[hostKey];
      bridge.deliver = () => { if (closed) postUnmountCallbacks++; };
      bridge.setEnvironment = () => { if (closed) postUnmountCallbacks++; };
      bridge.reply = () => { if (closed) postUnmountCallbacks++; };
      bridge.opened = () => { if (closed) postUnmountCallbacks++; };
      bridge.unmount = stop;
      bridge.events = null;
    }
    if (wasmKey && globalThis[wasmKey]) {
      globalThis[wasmKey].unmount = stop;
      globalThis[wasmKey].shown?.();
    }
    return done;
  }
};

let failWasm = false;
globalThis.fetch = async (url) => {
  const href = typeof url === "string" ? url : url.href;
  if (href.endsWith("/app.wasm")) {
    if (failWasm) return new Response("boom", { status: 500 });
    return new Response(minimalWasm, { status: 200, headers: { "Content-Type": "application/wasm" } });
  }
  throw new Error("unexpected fetch: " + href);
};

const config = {
  release: true,
  wasm: "app.wasm",
  wasmSize: minimalWasm.byteLength,
  exec: "wasm_exec.js",
  scripts: ["plugin.js"],
};

// 1. Mount and unmount an embedded app N=5 times on the same element.
const mountEl = makeElement("div");
const pendingCalls = [];
for (let i = 0; i < 5; i++) {
  const player = await mount(mountEl, "https://example.com/app/nsgo.json", {
    config,
    onProgress() {},
    host: {
      call(name, args) {
        return new Promise((resolve) => pendingCalls.push(() => resolve({ name, args })));
      },
      openURL(url) {
        return new Promise((resolve) => pendingCalls.push(() => resolve(url.startsWith("https://"))));
      },
    },
  });

  // While mounted: host, wasm, realm globals, realm iframe, and data-nsgo-mount exist.
  assert.ok(mountEl.dataset.nsgoMount, "mount " + i + ": missing dataset.nsgoMount");
  assert.equal(docEl.children.filter((c) => c.tagName === "IFRAME").length, 1, "mount " + i + ": expected 1 realm iframe");
  assert.equal(nsgoGlobals().length, 3, "mount " + i + ": expected 3 nsgo* globals, got " + nsgoGlobals());

  // Kick off an in-flight host call and openURL before unmounting.
  const bridge = globalThis[lastHostKey];
  bridge.call(1, "slow", "{}", false);
  bridge.openURL(2, "https://example.com/");

  const beforeUnmount = unmountCalls;
  player.unmount();
  // Calling unmount() twice must be idempotent.
  player.unmount();

  assert.equal(unmountCalls, beforeUnmount + 1, "mount " + i + ": unmount callback count");
  assert.deepEqual(nsgoGlobals(), [], "mount " + i + ": leftover globals");
  assert.equal(docEl.children.filter((c) => c.tagName === "IFRAME").length, 0, "mount " + i + ": leftover realm iframe");
  assert.equal(mountEl.dataset.nsgoMount, undefined, "mount " + i + ": leftover dataset.nsgoMount");

  // Post-unmount player API calls and late host promise resolutions must not fire callbacks.
  player.hostEvent("after", { ok: true });
  player.setAppearance("dark");
  player.setLocale("en-US");
  player.setFontScale(1.2);
  while (pendingCalls.length) pendingCalls.shift()();
  await new Promise((r) => realSetTimeout(r, 0));
  assert.equal(postUnmountCallbacks, 0, "mount " + i + ": callback fired after unmount");
  assert.equal(activeTimers.size, 0, "mount " + i + ": leaked timers");
}

// 2. Unmount called BEFORE WASM finishes booting (inside hostModule.createHost(player)).
{
  const el = makeElement("div");
  const startsBefore = goStarts;
  const fileBase = pathToFileURL(path.join(workDir, "nsgo.json")).href;
  const p = await mount(el, fileBase, {
    config: { ...config, host: "preboot-host.mjs" },
    onProgress() {},
  });
  assert.equal(goStarts, startsBefore, "pre-boot unmount should prevent Go from starting");
  p.unmount(); // idempotent
  assert.deepEqual(nsgoGlobals(), [], "pre-boot unmount left globals");
  assert.equal(docEl.children.filter((c) => c.tagName === "IFRAME").length, 0, "pre-boot unmount left realm iframe");
  assert.equal(el.dataset.nsgoMount, undefined, "pre-boot unmount left dataset.nsgoMount");
  assert.equal(activeTimers.size, 0, "pre-boot unmount leaked timers");
}

// 3. Failed mount (wasm HTTP 500 after realm iframe opened) leaves zero globals, iframes, or dataset.
{
  const el = makeElement("div");
  failWasm = true;
  await assert.rejects(() => mount(el, "https://example.com/app/nsgo.json", { config, onProgress() {} }));
  failWasm = false;
  await new Promise((r) => realSetTimeout(r, 0));
  assert.deepEqual(nsgoGlobals(), [], "failed mount left globals");
  assert.equal(docEl.children.filter((c) => c.tagName === "IFRAME").length, 0, "failed mount left realm iframe");
  assert.equal(el.dataset.nsgoMount, undefined, "failed mount left dataset.nsgoMount");
  assert.equal(activeTimers.size, 0, "failed mount leaked timers");
}

// 4. Standalone full-page mount with launch screen cancels hideLaunch timer and listener on unmount().
{
  launchEl = makeElement("div");
  bodyEl.append(launchEl);
  const before = unmountCalls;
  const player = await mount(null, "https://example.com/app/nsgo.json", {
    config: { ...config, scripts: [] },
  });
  // hideLaunch started a 1000ms timer and added a transitionend listener.
  assert.equal(activeTimers.size, 1, "expected hideLaunch timer before unmount");
  assert.equal(launchEl.listenerCount("transitionend"), 1, "expected transitionend listener before unmount");
  player.unmount();
  assert.equal(unmountCalls, before + 1, "standalone unmount did not call wasmObj.unmount");
  assert.equal(activeTimers.size, 0, "hideLaunch timer leaked after unmount");
  assert.equal(launchEl.listenerCount("transitionend"), 0, "transitionend listener leaked after unmount");
  assert.equal(launchEl.parent, null, "launch screen remained attached after unmount");
  assert.deepEqual(nsgoGlobals(), [], "standalone unmount left globals");
  launchEl = null;
}

assert.equal(postUnmountCallbacks, 0);
assert.equal(activeTimers.size, 0);
`
	harnessPath := filepath.Join(workDir, "unmount_test.mjs")
	if err := os.WriteFile(harnessPath, []byte(harness), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(jsBin, harnessPath, workDir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("nsgo.js unmount lifecycle test failed: %v\n%s", err, out)
	}
}
