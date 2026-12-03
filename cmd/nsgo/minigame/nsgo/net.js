// The web's network APIs on g, over a mini game's own: fetch, Headers, AbortController and AbortSignal over request, and WebSocket over connectSocket (wx.* on WeChat, tt.* on Douyin). They give Go what net/http's js/wasm transport (roundtrip_js.go) and code written for the browser's fetch and WebSocket call, so http.DefaultClient and those callers work unchanged.
//
// What the hosts cannot do, these cannot either: a release game reaches only the domains on its allow-lists (a refused domain rejects fetch with the host's errMsg, and fails a socket with an error and a 1006 close), a request's body is buffered whole each way, mode, credentials and cache are not honored, and a socket's binaryType is always arraybuffer, as the global has no Blob.

'use strict'

// The methods WeChat's request accepts; another rejects before reaching the host. Douyin's may be fewer, and refuses the rest with its own errMsg.
const METHODS = ['OPTIONS', 'GET', 'HEAD', 'POST', 'PUT', 'DELETE', 'TRACE', 'CONNECT']

// Statuses whose response has no body (the Fetch standard's null body statuses).
const NULL_BODY = [101, 103, 204, 205, 304]

/** An error with name, as a DOMException of that name would be; the global has no DOMException. */
function namedError(name, message) {
  const e = new Error(message)
  e.name = name
  return e
}

/** An iterator over list, as Headers' entries, keys and values return. */
function iterate(list) {
  let i = 0
  const it = {
    next: () => (i < list.length ? { done: false, value: list[i++] } : { done: true, value: undefined }),
  }
  if (typeof Symbol === 'function' && Symbol.iterator) it[Symbol.iterator] = () => it
  return it
}

/** Fetch's Headers: names compare without case and iterate lowercased and sorted, a name's values joined with ", " except set-cookie's. */
class Headers {
  constructor(init) {
    this._list = []
    if (init == null) return
    if (init instanceof Headers) {
      for (const [name, value] of init._list) this.append(name, value)
    } else if (Array.isArray(init)) {
      for (const pair of init) {
        if (!pair || pair.length !== 2) throw new TypeError('Headers: each pair needs a name and a value')
        this.append(pair[0], pair[1])
      }
    } else if (typeof init === 'object') {
      for (const name of Object.keys(init)) this.append(name, init[name])
    } else {
      throw new TypeError('Headers: the init is not an object')
    }
  }
  append(name, value) {
    this._list.push([String(name).toLowerCase(), String(value)])
  }
  set(name, value) {
    this.delete(name)
    this.append(name, value)
  }
  delete(name) {
    const key = String(name).toLowerCase()
    this._list = this._list.filter((e) => e[0] !== key)
  }
  get(name) {
    const key = String(name).toLowerCase()
    const values = this._list.filter((e) => e[0] === key).map((e) => e[1])
    return values.length ? values.join(', ') : null
  }
  has(name) {
    const key = String(name).toLowerCase()
    return this._list.some((e) => e[0] === key)
  }
  _sorted() {
    const names = [...new Set(this._list.map((e) => e[0]))].sort()
    const out = []
    for (const name of names) {
      if (name === 'set-cookie') {
        for (const e of this._list) if (e[0] === name) out.push([name, e[1]])
      } else {
        out.push([name, this.get(name)])
      }
    }
    return out
  }
  entries() {
    return iterate(this._sorted())
  }
  keys() {
    return iterate(this._sorted().map((e) => e[0]))
  }
  values() {
    return iterate(this._sorted().map((e) => e[1]))
  }
  forEach(f, thisArg) {
    for (const [name, value] of this._sorted()) f.call(thisArg, value, name, this)
  }
}
if (typeof Symbol === 'function' && Symbol.iterator) {
  Headers.prototype[Symbol.iterator] = Headers.prototype.entries
}

/** A minimal EventTarget: listeners by type, called after the on<type> property. */
class Target {
  constructor() {
    this._listeners = {}
  }
  addEventListener(type, f, options) {
    if (!f) return
    const list = this._listeners[type] || (this._listeners[type] = [])
    if (list.some((l) => l.f === f)) return
    list.push({ f, once: !!(options && typeof options === 'object' && options.once) })
  }
  removeEventListener(type, f) {
    const list = this._listeners[type]
    if (list) this._listeners[type] = list.filter((l) => l.f !== f)
  }
  dispatchEvent(event) {
    event.target = event.currentTarget = this
    const call = (f) => {
      try {
        if (typeof f === 'function') f.call(this, event)
        else if (f && typeof f.handleEvent === 'function') f.handleEvent(event)
      } catch (e) {
        // As a browser reports a listener's exception and goes on with the next.
        console.error(e)
      }
    }
    call(this['on' + event.type])
    for (const l of (this._listeners[event.type] || []).slice()) {
      if (l.once) this.removeEventListener(event.type, l.f)
      call(l.f)
    }
    return true
  }
}

/** Fetch's AbortSignal. */
class AbortSignal extends Target {
  constructor() {
    super()
    this.aborted = false
    this.reason = undefined
    this.onabort = null
  }
  throwIfAborted() {
    if (this.aborted) throw this.reason
  }
  _abort(reason) {
    if (this.aborted) return
    this.aborted = true
    this.reason = reason === undefined ? namedError('AbortError', 'The operation was aborted.') : reason
    this.dispatchEvent({ type: 'abort' })
  }
  static abort(reason) {
    const s = new AbortSignal()
    s._abort(reason)
    return s
  }
  static timeout(ms) {
    const s = new AbortSignal()
    setTimeout(() => s._abort(namedError('TimeoutError', 'The operation timed out.')), ms)
    return s
  }
}

/** Fetch's AbortController. */
class AbortController {
  constructor() {
    this.signal = new AbortSignal()
  }
  abort(reason) {
    this.signal._abort(reason)
  }
}

/** The bytes of view or buffer as an ArrayBuffer of their own, the only binary the hosts take. */
function bufferOf(data) {
  if (data instanceof ArrayBuffer) return data
  if (ArrayBuffer.isView(data)) return data.buffer.slice(data.byteOffset, data.byteOffset + data.byteLength)
  return null
}

/** A response's body as a stream read once: getReader's first read gives every byte, the second ends it. */
function bodyStream(response, U8) {
  const stream = {
    locked: false,
    getReader() {
      if (stream.locked) throw new TypeError('the body is locked')
      stream.locked = true
      response._used = true
      let done = false
      return {
        closed: Promise.resolve(),
        read() {
          if (response._aborted) return Promise.reject(response._aborted)
          if (done || response._bytes.byteLength === 0) {
            done = true
            return Promise.resolve({ done: true, value: undefined })
          }
          done = true
          return Promise.resolve({ done: false, value: new U8(response._bytes) })
        },
        cancel() {
          done = true
          return Promise.resolve()
        },
        releaseLock() {
          stream.locked = false
        },
      }
    },
    cancel() {
      response._used = true
      return Promise.resolve()
    },
  }
  return stream
}

/** Fetch's Response, over a host's answer. */
function makeResponse(g, init) {
  const r = {
    status: init.status,
    ok: init.status >= 200 && init.status < 300,
    statusText: '',
    headers: init.headers,
    url: init.url,
    redirected: false,
    type: init.type || 'basic',
    body: null,
    _bytes: init.bytes || new ArrayBuffer(0),
    _used: false,
    _aborted: null,
    get bodyUsed() {
      return r._used
    },
    arrayBuffer() {
      if (r._aborted) return Promise.reject(r._aborted)
      if (r._used) return Promise.reject(new TypeError('the body has been read'))
      r._used = true
      return Promise.resolve(r._bytes)
    },
    text() {
      return r.arrayBuffer().then((b) => new g.TextDecoder().decode(new g.Uint8Array(b)))
    },
    json() {
      return r.text().then((t) => JSON.parse(t))
    },
  }
  if (init.hasBody) r.body = bodyStream(r, g.Uint8Array)
  return r
}

/** A response's headers from the host's header object, with its cookies as set-cookie when the object lacks them. */
function responseHeaders(res) {
  const h = new Headers()
  const header = (res && res.header) || {}
  for (const name of Object.keys(header)) {
    const v = header[name]
    if (Array.isArray(v)) for (const x of v) h.append(name, x)
    else if (v != null) h.append(name, v)
  }
  if (!h.has('set-cookie') && res && Array.isArray(res.cookies)) for (const c of res.cookies) h.append('set-cookie', c)
  return h
}

/** fetch over api.request. */
function makeFetch(g, api) {
  return function fetch(input, init = {}) {
    init = init || {}
    const url = typeof input === 'string' ? input : input && typeof input.url === 'string' ? input.url : String(input)
    const method = String(init.method || (input && input.method) || 'GET').toUpperCase()
    const signal = init.signal || null
    if (!METHODS.includes(method)) {
      return Promise.reject(new TypeError(`fetch: this mini game host does not send ${method} requests; it sends ${METHODS.join(', ')}`))
    }
    if (signal && signal.aborted) return Promise.reject(signal.reason)
    const headers = new Headers(init.headers)
    let data
    const body = init.body
    if (body != null) {
      if (method === 'GET' || method === 'HEAD') return Promise.reject(new TypeError(`fetch: a ${method} request cannot have a body`))
      if (typeof body === 'string') {
        data = body
        if (!headers.has('content-type')) headers.set('content-type', 'text/plain;charset=UTF-8')
      } else {
        data = bufferOf(body)
        if (data == null) return Promise.reject(new TypeError('fetch: a body must be a string, an ArrayBuffer or a typed array here'))
        // The hosts send application/json when no type is given.
        if (!headers.has('content-type')) headers.set('content-type', 'application/octet-stream')
      }
    }
    const header = {}
    for (const [name, value] of headers._sorted()) {
      header[name] = name in header ? header[name] + ', ' + value : value
    }
    const redirect = init.redirect || 'follow'
    if (!['follow', 'manual', 'error'].includes(redirect)) return Promise.reject(new TypeError(`fetch: unknown redirect mode ${redirect}`))
    return new Promise((resolve, reject) => {
      let settled = false
      let task = null
      let response = null
      const onAbort = () => {
        const reason = signal.reason
        if (response) {
          response._aborted = reason
          return
        }
        if (settled) return
        settled = true
        if (task && typeof task.abort === 'function') task.abort()
        reject(reason)
      }
      const done = () => {
        if (signal) signal.removeEventListener('abort', onAbort)
      }
      if (signal) signal.addEventListener('abort', onAbort)
      // stopped settles a request that stopped at a redirect, as redirect asks.
      const stopped = (status) => {
        settled = true
        done()
        if (redirect === 'error') return reject(new TypeError(`fetch: ${url} redirected (${status}) and redirect is "error"`))
        response = makeResponse(g, { status: 0, headers: new Headers(), url, type: 'opaqueredirect', hasBody: false })
        resolve(response)
      }
      const options = {
        url,
        method,
        header,
        responseType: 'arraybuffer',
        // Any dataType but json leaves the body as the host received it.
        dataType: 'binary',
        success(res) {
          if (settled) return
          settled = true
          const status = res.statusCode | 0
          if (redirect !== 'follow' && status >= 300 && status < 400) return stopped(status)
          let bytes = res.data
          if (typeof bytes === 'string') bytes = new g.TextEncoder().encode(bytes).buffer
          else bytes = bufferOf(bytes) || new ArrayBuffer(0)
          response = makeResponse(g, {
            status,
            headers: responseHeaders(res),
            url,
            bytes,
            hasBody: method !== 'HEAD' && !NULL_BODY.includes(status),
          })
          resolve(response)
        },
        fail(err) {
          if (settled) return
          settled = true
          done()
          const msg = (err && err.errMsg) || 'request:fail'
          const e = new TypeError(msg)
          e.errMsg = msg
          if (err && err.errno != null) e.errno = err.errno
          if (err && err.errNo != null) e.errno = err.errNo
          reject(e)
        },
      }
      // WeChat stops at a redirect when asked; a host that ignores it follows, and the response is the last one.
      if (redirect !== 'follow') options.redirect = 'manual'
      if (data !== undefined) options.data = data
      task = api.request(options)
      if (redirect !== 'follow' && task && typeof task.onHeadersReceived === 'function') {
        // WeChat documents a stopped redirect as onHeadersReceived and the request ending, with no success promised, so a 3xx there settles it; success still does on a host that calls it.
        task.onHeadersReceived((res) => {
          if (settled || !res) return
          const header = res.header || {}
          const location = Object.keys(header).some((name) => name.toLowerCase() === 'location')
          const status = typeof res.statusCode === 'number' ? res.statusCode | 0 : location ? 302 : 0
          if (status >= 300 && status < 400) stopped(status)
        })
      }
    })
  }
}

/** The WebSocket API over api.connectSocket. */
function makeWebSocket(g, api) {
  class WebSocket extends Target {
    constructor(url, protocols) {
      super()
      url = String(url)
      if (!/^wss?:\/\//i.test(url)) throw namedError('SyntaxError', `WebSocket: ${url} is not a ws: or wss: URL`)
      const list = protocols == null ? [] : Array.isArray(protocols) ? protocols.map(String) : [String(protocols)]
      this.url = url
      this.readyState = WebSocket.CONNECTING
      this.protocol = ''
      this.extensions = ''
      this.bufferedAmount = 0
      this._binaryType = 'arraybuffer'
      this.onopen = this.onmessage = this.onerror = this.onclose = null
      this._closing = null
      this._errored = false
      const options = { url, fail: (err) => this._error(err) }
      if (list.length) options.protocols = list
      const task = api.connectSocket(options)
      this._task = task
      if (!task) {
        setTimeout(() => this._error({ errMsg: 'connectSocket:fail no task' }), 0)
        return
      }
      task.onOpen((res) => {
        if (this.readyState !== WebSocket.CONNECTING) return
        this.readyState = WebSocket.OPEN
        const header = (res && res.header) || {}
        for (const name of Object.keys(header)) {
          if (name.toLowerCase() === 'sec-websocket-protocol') this.protocol = String(header[name])
        }
        this.dispatchEvent({ type: 'open' })
      })
      task.onMessage((res) => {
        if (this.readyState !== WebSocket.OPEN && this.readyState !== WebSocket.CLOSING) return
        let data = res && res.data
        if (typeof data !== 'string') data = bufferOf(data) || new ArrayBuffer(0)
        this.dispatchEvent({ type: 'message', data, origin: '', lastEventId: '' })
      })
      task.onError((err) => this._error(err))
      task.onClose((res) => {
        let code = res && typeof res.code === 'number' ? res.code : null
        if (code == null) code = this._closing ? this._closing.code || 1005 : 1006
        this._finish(code, (res && res.reason) || '')
      })
    }
    get binaryType() {
      return this._binaryType
    }
    set binaryType(v) {
      // The global has no Blob, so binary messages are ArrayBuffers whichever is asked for.
      if (v === 'arraybuffer' || v === 'blob') this._binaryType = v
    }
    _error(err) {
      if (this.readyState === WebSocket.CLOSED || this._errored) return
      this._errored = true
      this.dispatchEvent({ type: 'error', message: (err && err.errMsg) || 'WebSocket error' })
      // The hosts may not report a close after an error; a browser always does, with 1006. A close the host reports first wins.
      setTimeout(() => this._finish(1006, ''), 0)
    }
    _finish(code, reason) {
      if (this.readyState === WebSocket.CLOSED) return
      this.readyState = WebSocket.CLOSED
      this.dispatchEvent({ type: 'close', code, reason, wasClean: code !== 1006 })
    }
    send(data) {
      if (this.readyState === WebSocket.CONNECTING) throw namedError('InvalidStateError', 'WebSocket: send before the socket opened')
      if (this.readyState !== WebSocket.OPEN) return
      if (typeof data !== 'string') {
        const buffer = bufferOf(data)
        if (buffer == null) throw new TypeError('WebSocket: send takes a string, an ArrayBuffer or a typed array here')
        data = buffer
      }
      this._task.send({ data })
    }
    close(code, reason) {
      if (code !== undefined && code !== 1000 && !(code >= 3000 && code <= 4999)) {
        throw namedError('InvalidAccessError', `WebSocket: close code ${code} is neither 1000 nor in 3000-4999`)
      }
      reason = reason === undefined ? '' : String(reason)
      if (reason.length > 123 || new g.TextEncoder().encode(reason).byteLength > 123) {
        throw namedError('SyntaxError', 'WebSocket: a close reason is at most 123 bytes')
      }
      if (this.readyState === WebSocket.CLOSING || this.readyState === WebSocket.CLOSED) return
      this.readyState = WebSocket.CLOSING
      this._closing = { code }
      const options = { reason }
      if (code !== undefined) options.code = code
      if (this._task) this._task.close(options)
    }
  }
  const states = { CONNECTING: 0, OPEN: 1, CLOSING: 2, CLOSED: 3 }
  for (const name of Object.keys(states)) {
    Object.defineProperty(WebSocket, name, { value: states[name], enumerable: true })
    Object.defineProperty(WebSocket.prototype, name, { value: states[name], enumerable: true })
  }
  return WebSocket
}

/** Installs Headers, AbortController and AbortSignal on g, fetch when api has request, and WebSocket when it has connectSocket. */
function install(g, api) {
  g.Headers = Headers
  g.AbortController = AbortController
  g.AbortSignal = AbortSignal
  if (api && typeof api.request === 'function') g.fetch = makeFetch(g, api)
  if (api && typeof api.connectSocket === 'function') g.WebSocket = makeWebSocket(g, api)
  return g
}

module.exports = { install, Headers, AbortController, AbortSignal, METHODS }
