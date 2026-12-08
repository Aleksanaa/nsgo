// NSGo's runtime in a mini game: it loads the app's WebAssembly (the engine and the app, in Go, tagged nsgominigame) with Go's wasm_exec.js after its subpackage and the resource subpackages nsgo.yaml preloads, painting a progress bar on the screen meanwhile, gives Go the bridge it calls (nsgoMP, as in mini programs) and the screen canvas Go paints every view on, loads the other resource subpackages the first time Go reads one of their files, and hands the host's frames, touches, keyboard, show and hide and resizes back to Go.
//
// A mini game has no pages and no DOM: Go runs in a global object of its own, g, built as the mini programs' runtime.js builds it, and polyfills.js adds what Go's packages reach for on the web before Go starts.
//
// Everything the host provides comes through host, so tests run it with stand-ins.

'use strict'

const goExec = require('./wasm_exec.js')
const config = require('./config.js')
const { globalOf, apiOf } = require('./api.js')
const { instantiate, osOf, deviceModelOf, followNetwork, goGlobal, TextEncoder, TextDecoder } = require('./runtime.js')
const signin = require('./signin.js')
const hostAPIs = require('./host.js')
const { updateManager } = require('./updates.js')
const pixels = require('./pixels.js')
const random = require('./random.js')
const polyfills = require('./polyfills.js')

// Where each platform loads WebAssembly from the code package.
const LOADERS = {
  wechat: ['WXWebAssembly'],
  douyin: ['TTWebAssembly', 'WebAssembly'],
}

/** The platform's APIs as the mini programs' Go code calls them: a mini game's canvases stand in for the offscreen canvases and their images that mini programs create. */
function gameAPI(base) {
  const api = Object.create(base)
  if (typeof base.createOffscreenCanvas !== 'function') {
    // Every canvas a mini game creates after its first, the screen, is offscreen.
    api.createOffscreenCanvas = (o = {}) => {
      const canvas = base.createCanvas()
      canvas.width = o.width || 1
      canvas.height = o.height || 1
      return canvas
    }
  }
  const create = api.createOffscreenCanvas
  api.createOffscreenCanvas = (o) => {
    const canvas = create.call(base, o)
    if (canvas && typeof canvas.createImage !== 'function' && typeof base.createImage === 'function') {
      canvas.createImage = () => base.createImage()
    }
    return canvas
  }
  return api
}

/** The mini game's APIs the runtime uses. */
function gameHost(platform = config.platform || 'wechat') {
  const api = gameAPI(apiOf(platform, globalOf(platform)))
  // The first canvas a mini game creates is the screen.
  const screen = api.createCanvas()
  const measuring = api.createOffscreenCanvas({ type: '2d', width: 1, height: 1 }).getContext('2d')
  /* global requestAnimationFrame, cancelAnimationFrame */
  const raf = typeof requestAnimationFrame === 'function' ? requestAnimationFrame : (f) => setTimeout(() => f(Date.now()), 16)
  const caf = typeof cancelAnimationFrame === 'function' ? cancelAnimationFrame : (t) => clearTimeout(t)
  // network is the last state the host reported (runtime.js's followNetwork); an event sets it before the next snapshot reads it.
  const network = { state: undefined }
  return {
    api,
    screen,
    network,
    instantiate: (path, imports) => instantiate(LOADERS[platform] || LOADERS.wechat, path, imports),
    /** Loads subpackage name, calling onProgress with the task's progress events ({ progress } in percent, totalBytesWritten, totalBytesExpectedToWrite). */
    loadSubpackage: (name, onProgress) =>
      new Promise((resolve, reject) => {
        if (!api.loadSubpackage) return resolve()
        const task = api.loadSubpackage({ name, success: resolve, fail: reject })
        if (onProgress && task && typeof task.onProgressUpdate === 'function') task.onProgressUpdate(onProgress)
      }),
    measure(font, text, lang) {
      measuring.font = font
      if ('lang' in measuring) measuring.lang = lang || 'inherit'
      return measuring.measureText(text).width
    },
    measureMetrics(font, lang) {
      measuring.font = font
      if ('lang' in measuring) measuring.lang = lang || 'inherit'
      const cap = measuring.measureText('H')
      const small = measuring.measureText('x')
      const asc = cap && cap.fontBoundingBoxAscent
      const desc = cap && cap.fontBoundingBoxDescent
      if (!(asc > 0) || !(desc >= 0)) return null
      return [asc, desc, (small && small.actualBoundingBoxAscent) || 0, (cap && cap.actualBoundingBoxAscent) || 0]
    },
    device: () => gameDevice(api, network.state),
    random: random.hostSource(api, globalCrypto()),
    now: () => Date.now(),
    setTimeout: (f, ms) => setTimeout(f, ms),
    clearTimeout: (t) => clearTimeout(t),
    requestFrame: (f) => raf(f),
    cancelFrame: (t) => caf(t),
    on(name, f) {
      if (typeof api[name] === 'function') api[name](f)
    },
  }
}

/** The host's own standard crypto object, if its global has one. */
function globalCrypto() {
  /* global crypto */
  return typeof crypto !== 'undefined' ? crypto : undefined
}

/** The text of a host's failure: its errMsg, an Error's message, or the value itself. */
function errorText(err) {
  return String((err && (err.errMsg || err.message)) || err)
}

/**
 * The resource subpackages nsgo.yaml's minigame.subpackages lays out (config.subpackages, config.assets: the subpackage each moved resource is in, by its path under resources/): where an asset: path's file is, and each subpackage loaded once whoever asks, from preload before Go starts or from Go's first read of one of its files. A load that fails is forgotten, so the next read tries again.
 */
function resourcePackages(host, subpackages = [], assets = {}) {
  const byName = {}
  for (const s of subpackages) byName[s.name] = s
  const loads = {}
  const loaded = new Set()
  const folder = (path) => {
    const s = byName[assets[path]]
    return s ? s.root + 'resources/' : 'resources/'
  }
  const load = (name, onProgress) => {
    if (!loads[name]) {
      loads[name] = host.loadSubpackage(name, onProgress).then(
        () => {
          loaded.add(name)
        },
        (err) => {
          delete loads[name]
          throw err
        },
      )
    }
    return loads[name]
  }
  return {
    load,
    /** The package path of an asset: path's file. */
    path: (path) => folder(path) + path,
    /** The folders to read an asset: path from, with and without a leading slash, as hosts differ. */
    roots: (path) => ['/' + folder(path), folder(path)],
    /** The subpackage to load before an asset: path can be read, or null. */
    pending: (path) => {
      const name = assets[path]
      return name && byName[name] && !loaded.has(name) ? name : null
    },
  }
}

/** The loader's colors from config.loader (nsgo.yaml's launch_screen), else the system's appearance: the background, and the bar in the color legible on it. */
function loaderColors(colors = {}, dark = false) {
  const background = colors.background || (dark ? '#000000' : '#ffffff')
  let progress = colors.progress
  if (!progress) {
    const n = parseInt(background.slice(1), 16)
    const lin = (v) => ((v /= 255) <= 0.04045 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4))
    const lum = 0.2126 * lin((n >> 16) & 255) + 0.7152 * lin((n >> 8) & 255) + 0.0722 * lin(n & 255)
    progress = lum < 0.179 ? '#ffffff' : '#000000'
  }
  return { background, progress }
}

/** The screen's WebGL 2 attributes, minigame_gl.go's screenAttributes: a canvas keeps those it first gave its context with, and Go draws on the context the loader takes. */
const SCREEN_GL = { alpha: true, premultipliedAlpha: true, antialias: false, depth: false, stencil: false, preserveDrawingBuffer: true }

/** Tries WebGL 2 for a game built with shaders on a canvas of its own, as minigame_gl.go's probeWebGL2 does, before the loader takes a context on the screen, which keeps the first kind it gives: the host must give a webgl2 context that says it is WebGL 2 and links a GLSL ES 3.00 program, which WeChat on iOS outside its high-performance modes is reported not to. Returns '' when it works, else why not; the probe's context is let go after. */
function probeWebGL2(api) {
  if (typeof api.createCanvas !== 'function') return 'the host makes no canvas to try WebGL 2 on'
  let gl = null
  try {
    const canvas = api.createCanvas()
    if (!canvas) return 'the host made no canvas to try WebGL 2 on'
    canvas.width = 1
    canvas.height = 1
    gl = canvas.getContext('webgl2', SCREEN_GL)
    if (!gl) return 'the host has no WebGL 2'
    const version = gl.getParameter(gl.VERSION)
    if (typeof version !== 'string' || !version.includes('WebGL 2')) return "the host's webgl2 context is " + version
    const shader = (type, source) => {
      const sh = gl.createShader(type)
      gl.shaderSource(sh, source)
      gl.compileShader(sh)
      return sh
    }
    const vs = shader(gl.VERTEX_SHADER, '#version 300 es\nin vec2 p;\nvoid main() { gl_Position = vec4(p, 0.0, 1.0); }\n')
    const fs = shader(gl.FRAGMENT_SHADER, '#version 300 es\nprecision mediump float;\nout vec4 c;\nvoid main() { c = vec4(1.0); }\n')
    const prog = gl.createProgram()
    gl.attachShader(prog, vs)
    gl.attachShader(prog, fs)
    gl.linkProgram(prog)
    const linked = gl.getShaderParameter(vs, gl.COMPILE_STATUS) && gl.getShaderParameter(fs, gl.COMPILE_STATUS) && gl.getProgramParameter(prog, gl.LINK_STATUS)
    gl.deleteProgram(prog)
    gl.deleteShader(vs)
    gl.deleteShader(fs)
    return linked ? '' : "the host's WebGL 2 does not link a GLSL ES 3.00 program"
  } catch (err) {
    return errorText(err)
  } finally {
    const lose = gl && gl.getExtension('WEBGL_lose_context')
    if (lose) lose.loseContext()
  }
}

/** The screen's context the loader paints with: its WebGL 2 context in a game built with shaders (gl) where the host's works, which Go then draws on, else its 2D one. webgl2 is the verdict Go follows: true, why not, or undefined where the game draws in 2D. */
function screenContext(host, gl) {
  if (typeof host.screen.getContext !== 'function') return { ctx: null, webgl2: gl ? 'the screen gives no context' : undefined }
  if (gl) {
    const failure = probeWebGL2(host.api)
    const ctx = failure ? null : host.screen.getContext('webgl2', SCREEN_GL)
    if (ctx) return { ctx, gl: true, webgl2: true }
    return { ctx: host.screen.getContext('2d'), webgl2: failure || 'the screen gives no WebGL 2 context' }
  }
  return { ctx: host.screen.getContext('2d'), webgl2: undefined }
}

/** Paints the loader on screen through surface, the context screenContext took on it: the background, and a bar 4 points high and at most 192 wide, filled to fraction (0 to 1), as the web's loading page shows. Go's first frame paints over it. */
function paintLoader(surface, screen, device, colors, fraction) {
  const { ctx, gl } = surface
  if (!ctx) return
  const r = device.pixelRatio
  const w = screen.width
  const h = screen.height
  const barW = Math.round(Math.min(192 * r, w * 0.6))
  const barH = Math.round(4 * r)
  const x = Math.round((w - barW) / 2)
  const y = Math.round((h - barH) / 2)
  const filled = Math.round(barW * Math.max(0, Math.min(1, fraction)))
  if (gl) {
    // Clears of scissored rectangles, with no program to link: WebGL's rows count up from the bottom, and the track is the bar's color at 22% over the background, as 2D draws it.
    const rgb = (hex) => [16, 8, 0].map((s) => ((parseInt(hex.slice(1), 16) >> s) & 255) / 255)
    const bg = rgb(colors.background)
    const fg = rgb(colors.progress)
    const fill = (c, rx, rw) => {
      if (rw <= 0) return
      ctx.scissor(rx, h - y - barH, rw, barH)
      ctx.clearColor(c[0], c[1], c[2], 1)
      ctx.clear(ctx.COLOR_BUFFER_BIT)
    }
    ctx.viewport(0, 0, w, h)
    ctx.disable(ctx.SCISSOR_TEST)
    ctx.clearColor(bg[0], bg[1], bg[2], 1)
    ctx.clear(ctx.COLOR_BUFFER_BIT)
    ctx.enable(ctx.SCISSOR_TEST)
    fill(bg.map((b, i) => b + (fg[i] - b) * 0.22), x, barW)
    fill(fg, x, filled)
    ctx.disable(ctx.SCISSOR_TEST)
    return
  }
  ctx.save()
  ctx.globalAlpha = 1
  ctx.fillStyle = colors.background
  ctx.fillRect(0, 0, w, h)
  ctx.fillStyle = colors.progress
  ctx.globalAlpha = 0.22
  ctx.fillRect(x, y, barW, barH)
  ctx.globalAlpha = 1
  ctx.fillRect(x, y, filled, barH)
  ctx.restore()
}

/** What Go reads of the screen and the device (miniprogram.go's environment): the screen's size, the safe area within it, the appearance and the system. A mini game fills the screen, so the safe area is the screen's. */
function gameDevice(api, network) {
  const win = api.getWindowInfo ? api.getWindowInfo() : api.getSystemInfoSync()
  const base = api.getAppBaseInfo ? api.getAppBaseInfo() : api.getSystemInfoSync()
  const dev = api.getDeviceInfo ? api.getDeviceInfo() : api.getSystemInfoSync()
  const width = win.windowWidth || win.screenWidth
  const height = win.windowHeight || win.screenHeight
  const safe = win.safeArea || { top: 0, left: 0, right: width, bottom: height }
  const snapshot = {
    width,
    height,
    pixelRatio: win.pixelRatio || 2,
    dark: base.theme === 'dark',
    fontScale: base.fontSizeScaleFactor || 1,
    language: base.language || 'zh_CN',
    os: osOf(dev.platform, dev.system),
    deviceModel: deviceModelOf(dev),
    osVersion: String(dev.system || '').replace(/^[^0-9]*/, ''),
    tablet: Math.min(win.screenWidth || width, win.screenHeight || height) >= 600,
    safeTop: Math.max(0, safe.top || 0),
    safeLeft: Math.max(0, safe.left || 0),
    safeRight: Math.max(0, width - (safe.right || width)),
    safeBottom: Math.max(0, height - (safe.bottom || height)),
    pointer: 'coarse',
    audio: typeof api.createInnerAudioContext === 'function',
    webAudio: typeof api.createWebAudioContext === 'function',
  }
  // The host's capsule, its menu and close buttons over the screen's top right, which the safe area leaves out (wx and tt both have getMenuButtonBoundingClientRect); a host without it, or one that reports an empty frame, leaves it out.
  const menu = typeof api.getMenuButtonBoundingClientRect === 'function' ? api.getMenuButtonBoundingClientRect() : null
  if (menu && menu.width > 0 && menu.height > 0) snapshot.menuButton = { x: menu.left, y: menu.top, width: menu.width, height: menu.height }
  // A host that has not reported leaves the state out, so Go keeps its fallback.
  if (network) snapshot.network = network
  return snapshot
}

/** A touch event's fingers as Go reads them: [id, x, y] each, in screen points. */
function fingers(list) {
  const out = []
  for (let i = 0; list && i < list.length; i++) {
    const t = list[i]
    out.push([t.identifier, t.clientX != null ? t.clientX : t.pageX, t.clientY != null ? t.clientY : t.pageY])
  }
  return out
}

/** Sizes the screen canvas in pixels for the device. */
function sizeScreen(screen, d) {
  const w = Math.round(d.width * d.pixelRatio)
  const h = Math.round(d.height * d.pixelRatio)
  if (screen.width !== w) screen.width = w
  if (screen.height !== h) screen.height = h
}

/** Starts the game; resolves to the running game (stop). */
function start(host = gameHost()) {
  let stopped = false
  let frame = null
  let ready
  const started = new Promise((resolve) => (ready = resolve))
  const packages = resourcePackages(host, config.subpackages, config.assets)
  const device = host.device()
  sizeScreen(host.screen, device)
  const bridge = {
    // Set by Go: event(name, id, ...).
    event: null,
    api: host.api,
    canSignIn: signin.available(config.platform, host.api),
    signIn: (options) => signin.signIn(config.platform, host.api, options),
    // The host APIs package miniprogram reaches (host.js), the ranking's open data context when game.json declares one.
    host: hostAPIs.createHost(config.platform, host.api, { game: true, openData: config.openData || '' }),
    canSpeak: false,
    // Whether crypto.getRandomValues was seeded from the host's secure source (random.js), set before Go runs; Go reports it as core.Env.HasSecureRandom.
    secureRandom: false,
    updates: updateManager(['none', 'steam'].includes(config.env?.NSGO_UPDATE_CHANNEL) ? null : host.api),
    pixelImages: false,
    pixelCanvas: (bytes, width, height) => pixels.offscreen(host.api, bytes, width, height),
    ready: () => ready(),
    device: () => host.device(),
    measure: (font, text, lang) => host.measure(font, text, lang),
    measureMetrics: (font, lang) => host.measureMetrics(font, lang),
    navigationColors() {},
    // A mini game has no render layer to hand operations to.
    submit() {},
    tick() {
      if (frame != null || stopped) return
      frame = host.requestFrame(() => {
        frame = null
        if (!stopped && bridge.event) bridge.event('frame', 0)
      })
    },
    // Mini games only.
    platform: config.platform,
    screen: host.screen,
    /** The package path an asset: path's file is at: its subpackage's resources/ folder, else the main package's. */
    assetPath: (path) => packages.path(path),
    /** The folders the asset reader reads an asset: path from. */
    assetRoots: (path) => packages.roots(path),
    /** The subpackage an asset: path is in that is not loaded yet, or null when it can be read now. */
    assetSubpackage: (path) => packages.pending(path),
    /** Loads subpackage name, once whoever asks; done(null) once it is loaded, or done with the reason it did not load. */
    loadSubpackage(name, done) {
      packages.load(name).then(
        () => done(null),
        (err) => done(errorText(err)),
      )
    },
    createImage: () => host.api.createImage(),
    showKeyboard: (options) => host.api.showKeyboard && host.api.showKeyboard(options),
    updateKeyboard: (options) => host.api.updateKeyboard && host.api.updateKeyboard(options),
    hideKeyboard: () => host.api.hideKeyboard && host.api.hideKeyboard({}),
    /** Loads the font file at path (the user's data folder or the package); the family the host loaded it as, or null. */
    loadFont: (path) => (typeof host.api.loadFont === 'function' ? host.api.loadFont(path) || null : null),
  }
  const generator = random.createGenerator()
  let seeding = null
  const g = goGlobal(host, bridge, generator)
  // wasm_exec.js only checks that run gets an instance. WeChat DevTools' simulator makes WXWebAssembly's instances in another realm, where instanceof Object is false, so any object passes (#3135).
  goExec(g, TextEncoder, TextDecoder, g.performance, g.crypto, { Instance: { [Symbol.hasInstance]: (v) => v !== null && typeof v === 'object' } })
  const go = new g.Go()
  go.env = Object.assign({}, config.env, { NSGO_WASM: 'nsgoWasm' })
  const send = (...args) => {
    if (!stopped && bridge.event) bridge.event(...args)
  }
  // The module's subpackage and the preloaded ones load together, the bar filling with each one's share of their bytes.
  const preload = [{ name: config.subpackage, bytes: config.moduleBytes }]
    .concat((config.subpackages || []).filter((s) => s.preload))
    .map((s) => ({ name: s.name, bytes: Math.max(1, s.bytes || 0), done: 0 }))
  const total = preload.reduce((n, p) => n + p.bytes, 0)
  const colors = loaderColors(config.loader, device.dark)
  const surface = screenContext(host, config.webgl)
  if (surface.webgl2 !== undefined) bridge.webgl2 = surface.webgl2
  const progress = () => paintLoader(surface, host.screen, device, colors, preload.reduce((n, p) => n + p.bytes * p.done, 0) / total)
  return random
    .seed(generator, host.random, host)
    .then((s) => {
      seeding = s
      bridge.secureRandom = s.secure
    })
    .then(() => {
      progress()
      return Promise.all(
        preload.map((p) =>
          packages
            .load(p.name, (res) => {
              p.done = Math.max(p.done, Math.min(1, ((res && res.progress) || 0) / 100))
              progress()
            })
            .then(() => {
              p.done = 1
              progress()
            }),
        ),
      )
    })
    .then(() => host.instantiate(config.wasm, go.importObject))
    .then((result) => {
      polyfills.install(g, host)
      go.run(result.instance || result).catch((err) => console.error('nsgo: the game stopped', err))
      return started
    })
    .then(() => {
      const touch = (phase) => (e) => send('gtouch', 0, phase, fingers(e.changedTouches), fingers(e.touches))
      host.on('onTouchStart', touch(0))
      host.on('onTouchMove', touch(1))
      host.on('onTouchEnd', touch(2))
      host.on('onTouchCancel', touch(3))
      // A host may call these within showKeyboard or hideKeyboard, which Go calls: Go hears of them once that call has returned, in order.
      const keyboard = (name) => (e) => {
        const value = String((e && e.value) || '')
        Promise.resolve().then(() => send(name, 0, value))
      }
      host.on('onKeyboardInput', keyboard('kbinput'))
      host.on('onKeyboardConfirm', keyboard('kbconfirm'))
      host.on('onKeyboardComplete', keyboard('kbcomplete'))
      // Physical keyboard events (PC/Mac WeChat and DevTools' simulator): register only when the host API offers them.
      const key = (name) => (e) => {
        if (!e) return
        send(name, 0, String(e.key || ''), String(e.code || ''), Number(e.timeStamp) || 0)
      }
      const keyDown = host.api && typeof host.api.onKeyDown === 'function' ? key('keydown') : null
      const keyUp = host.api && typeof host.api.onKeyUp === 'function' ? key('keyup') : null
      if (keyDown) host.on('onKeyDown', keyDown)
      if (keyUp) host.on('onKeyUp', keyUp)
      host.on('onWindowResize', () => {
        sizeScreen(host.screen, host.device())
        send('device', 0)
      })
      host.on('onShow', () => send('lifecycle', 0, true))
      host.on('onHide', () => send('lifecycle', 0, false))
      const unfollowNetwork = followNetwork(host, send)
      return {
        stop() {
          unfollowNetwork()
          if (keyDown && typeof host.api.offKeyDown === 'function') host.api.offKeyDown(keyDown)
          if (keyUp && typeof host.api.offKeyUp === 'function') host.api.offKeyUp(keyUp)
          stopped = true
          if (typeof bridge.closeUpdates === 'function') bridge.closeUpdates()
          if (seeding) seeding.stop()
          if (frame != null) host.cancelFrame(frame)
        },
      }
    })
}

module.exports = { start, gameHost, gameAPI, gameDevice, resourcePackages, loaderColors, paintLoader, screenContext, probeWebGL2, fingers }
