package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/internal/jsvm"
)

// netTestVM loads the mini game runtime and gives the script: net (net.js's exports), newG (a global with what net.js reads of g), a stand-in request and connectSocket that record their calls in reqs and socks, and setTimeout whose callbacks run on flush.
func netTestVM(t *testing.T) *jsvm.Runtime {
	t.Helper()
	vm := runRandomModule(t)
	loadMiniGameRuntime(t, vm)
	runJS(t, vm, `var timers = []
function setTimeout(f) { timers.push(f); return timers.length }
function flush() { while (timers.length) timers.shift()() }
var rt = require('./runtime.js')
var net = require('./net.js')
var reqs = [], socks = []
var api = {
  request(o) {
    var task = { aborted: false, abort() { task.aborted = true }, onHeadersReceived(f) { task.headers = f } }
    reqs.push({ o: o, task: task })
    return task
  },
  connectSocket(o) {
    var task = { sent: [], closed: [], h: {} }
    ;['onOpen', 'onMessage', 'onError', 'onClose'].forEach(function (n) { task[n] = function (f) { task.h[n] = f } })
    task.send = function (x) { task.sent.push(x.data) }
    task.close = function (x) { task.closed.push(x) }
    socks.push({ o: o, task: task })
    return task
  },
}
function newG() { return net.install({ Uint8Array: Uint8Array, TextEncoder: rt.TextEncoder, TextDecoder: rt.TextDecoder }, api) }
function bytes(b) { return Array.prototype.join.call(new Uint8Array(b), ',') }
function buf(a) { return new Uint8Array(a).buffer }`)
	return vm
}

func TestMiniGameHeaders(t *testing.T) {
	vm := netTestVM(t)
	runJS(t, vm, `var g = newG()
var h = new g.Headers()
h.append('X-Multi', '1'); h.append('x-multi', '2'); h.append('Content-Type', 'text/plain'); h.append('Set-Cookie', 'a=1'); h.append('set-cookie', 'b=2')
check(h.get('X-MULTI') === '1, 2', 'get joins values without case ' + h.get('X-MULTI'))
check(h.get('missing') === null, 'a missing name is not null')
check(h.has('content-type') && !h.has('accept'), 'has')
var seen = [], it = h.entries(), n
while (!(n = it.next()).done) seen.push(n.value[0] + '=' + n.value[1])
check(seen.join('|') === 'content-type=text/plain|set-cookie=a=1|set-cookie=b=2|x-multi=1, 2', 'entries ' + seen.join('|'))
h.set('x-multi', '3'); h.delete('Set-Cookie')
var each = []
h.forEach(function (v, k) { each.push(k + '=' + v) })
check(each.join('|') === 'content-type=text/plain|x-multi=3', 'forEach ' + each.join('|'))
var fromObject = new g.Headers({ Accept: 'a' }), fromPairs = new g.Headers([['Accept', 'b']]), copy = new g.Headers(fromObject)
check(fromObject.get('accept') === 'a' && fromPairs.get('ACCEPT') === 'b' && copy.get('Accept') === 'a', 'init forms')
check(h.keys().next().value === 'content-type' && h.values().next().value === 'text/plain', 'keys and values')`)
}

func TestMiniGameFetchSendsAndReads(t *testing.T) {
	vm := netTestVM(t)
	runJS(t, vm, `var g = newG()
check(typeof g.fetch === 'function' && typeof g.AbortController === 'function' && typeof g.AbortSignal === 'function', 'not installed')
var hs = new g.Headers(); hs.append('X-Token', 't')
var ac = new g.AbortController()
var body = new Uint8Array([9, 1, 2, 3, 9]).subarray(1, 4)
var res = null, failed = null
g.fetch('https://example.com/a', { method: 'post', headers: hs, body: body, signal: ac.signal, credentials: 'same-origin' }).then(function (r) { res = r }, function (e) { failed = e })
var o = reqs[0].o
check(o.url === 'https://example.com/a' && o.method === 'POST', 'url and method ' + o.url + ' ' + o.method)
check(o.data instanceof ArrayBuffer && bytes(o.data) === '1,2,3', 'the body is not its own ArrayBuffer ' + bytes(o.data))
check(o.responseType === 'arraybuffer' && o.dataType !== 'json', 'response type ' + o.responseType + ' ' + o.dataType)
check(o.header['x-token'] === 't' && o.header['content-type'] === 'application/octet-stream', 'header ' + JSON.stringify(o.header))
check(!('redirect' in o), 'follow asked the host for manual redirects')
o.success({ statusCode: 201, header: { 'Content-Type': 'a/b', 'Content-Length': '3' }, cookies: ['c=1'], data: buf([1, 2, 3]) })`)
	runJS(t, vm, `if (failed) throw failed
check(res.status === 201 && res.ok === true && res.statusText === '', 'status ' + res.status)
check(res.url === 'https://example.com/a' && res.redirected === false && res.type === 'basic', 'url, redirected, type')
check(res.headers.get('content-type') === 'a/b' && res.headers.get('Set-Cookie') === 'c=1', 'headers')
var reader = res.body.getReader(), chunks = [], ended = false, second = null
try { res.body.getReader() } catch (e) { second = e }
check(second instanceof TypeError, 'a second reader was given')
reader.read().then(function (c) {
  check(!c.done && c.value instanceof Uint8Array, 'first read')
  chunks.push(bytes(c.value))
  return reader.read()
}).then(function (c) { ended = c.done })
var again = null
res.arrayBuffer().then(null, function (e) { again = e })`)
	runJS(t, vm, `check(chunks.join() === '1,2,3' && ended, 'read ' + chunks.join() + ' ' + ended)
check(again instanceof TypeError && res.bodyUsed, 'a read body was read again')
var text = null, json = null, ab = null
g.fetch('https://example.com/t').then(function (r) { return r.text() }).then(function (t) { text = t })
g.fetch('https://example.com/j').then(function (r) { return r.json() }).then(function (j) { json = j })
g.fetch('https://example.com/b').then(function (r) { return r.arrayBuffer() }).then(function (b) { ab = b })
check(reqs[1].o.method === 'GET' && !('data' in reqs[1].o), 'a GET without a body')
reqs[1].o.success({ statusCode: 200, header: {}, data: buf([104, 105]) })
reqs[2].o.success({ statusCode: 200, header: {}, data: buf([123, 34, 97, 34, 58, 49, 125]) })
reqs[3].o.success({ statusCode: 404, header: {}, data: buf([7]) })`)
	runJS(t, vm, `check(text === 'hi', 'text ' + text)
check(json && json.a === 1, 'json ' + JSON.stringify(json))
check(ab instanceof ArrayBuffer && bytes(ab) === '7', 'arrayBuffer ' + ab)
var head = null, empty = null
g.fetch('https://example.com/h', { method: 'HEAD' }).then(function (r) { head = r; return r.arrayBuffer() }).then(function (b) { empty = b })
reqs[4].o.success({ statusCode: 200, header: {}, data: buf([]) })
var strBody = null
g.fetch('https://example.com/s', { method: 'PUT', body: 'x' })
strBody = reqs[5].o`)
	runJS(t, vm, `check(head.body === null && empty.byteLength === 0, 'HEAD has a body')
check(strBody.data === 'x' && strBody.header['content-type'] === 'text/plain;charset=UTF-8', 'a string body ' + JSON.stringify(strBody))`)
}

func TestMiniGameFetchFailsAndAborts(t *testing.T) {
	vm := netTestVM(t)
	runJS(t, vm, `var g = newG()
var refused = null, aborted = null, patch = null, late = null, lateRead = null, early = null
g.fetch('https://not-allowed.example/').then(null, function (e) { refused = e })
reqs[0].o.fail({ errMsg: 'request:fail url not in domain list', errno: 600002 })
var ac = new g.AbortController()
var onabort = 0
ac.signal.onabort = function () { onabort++ }
g.fetch('https://example.com/slow', { signal: ac.signal }).then(function () { aborted = 'resolved' }, function (e) { aborted = e })
ac.abort()
reqs[1].o.success({ statusCode: 200, header: {}, data: buf([1]) })
var n = reqs.length
g.fetch('https://example.com/p', { method: 'PATCH' }).then(null, function (e) { patch = e })
var patchSent = reqs.length !== n
var ac2 = new g.AbortController()
g.fetch('https://example.com/later', { signal: ac2.signal }).then(function (r) { late = r })
reqs[2].o.success({ statusCode: 200, header: {}, data: buf([1]) })
g.fetch('https://example.com/early', { signal: g.AbortSignal.abort() }).then(null, function (e) { early = e })`)
	runJS(t, vm, `check(refused instanceof Error && refused.errMsg === 'request:fail url not in domain list' && refused.errno === 600002, 'refusal ' + refused)
check(String(refused).indexOf('not in domain list') >= 0, 'the refusal does not name why: ' + String(refused))
check(aborted instanceof Error && aborted.name === 'AbortError' && reqs[1].task.aborted && onabort === 1, 'abort ' + aborted)
check(patch instanceof TypeError && !patchSent, 'PATCH reached the host')
check(early && early.name === 'AbortError' && reqs.length === 3, 'an aborted signal still sent')
ac2.abort()
late.body.getReader().read().then(null, function (e) { lateRead = e })`)
	runJS(t, vm, `check(lateRead && lateRead.name === 'AbortError', 'reading an aborted body ' + lateRead)`)
}

func TestMiniGameFetchRedirectModes(t *testing.T) {
	vm := netTestVM(t)
	runJS(t, vm, `var g = newG()
var manual = null, refused = null
g.fetch('https://example.com/r', { redirect: 'manual' }).then(function (r) { manual = r })
check(reqs[0].o.redirect === 'manual', 'manual was not asked of the host')
reqs[0].o.success({ statusCode: 302, header: { Location: '/x' }, data: buf([]) })
g.fetch('https://example.com/r', { redirect: 'error' }).then(null, function (e) { refused = e })
reqs[1].o.success({ statusCode: 301, header: { Location: '/x' }, data: buf([]) })`)
	runJS(t, vm, `check(manual.type === 'opaqueredirect' && manual.status === 0 && !manual.ok && manual.body === null, 'manual ' + manual.type + ' ' + manual.status)
check(refused instanceof TypeError, 'redirect error resolved')`)
}

// TestMiniGameFetchRedirectOnHeaders checks a redirect that stops with onHeadersReceived and no success, as WeChat documents redirect "manual".
func TestMiniGameFetchRedirectOnHeaders(t *testing.T) {
	vm := netTestVM(t)
	runJS(t, vm, `var g = newG()
var manual = null, refused = null, plain = null
g.fetch('https://example.com/r', { redirect: 'manual' }).then(function (r) { manual = r })
reqs[0].task.headers({ header: { location: '/x' } })
g.fetch('https://example.com/r', { redirect: 'error' }).then(null, function (e) { refused = e })
reqs[1].task.headers({ statusCode: 307, header: {} })
g.fetch('https://example.com/ok', { redirect: 'manual' }).then(function (r) { plain = r })
reqs[2].task.headers({ statusCode: 200, header: { 'Content-Type': 'text/plain' } })
reqs[2].o.success({ statusCode: 200, header: { 'Content-Type': 'text/plain' }, data: buf([104, 105]) })
check(!reqs[3], 'a request was sent twice')
reqs[0].o.success({ statusCode: 302, header: { Location: '/x' }, data: buf([]) })
check(typeof g.fetch('https://example.com/f').then === 'function' && !reqs[3].task.headers, 'follow listened for headers')`)
	runJS(t, vm, `check(manual && manual.type === 'opaqueredirect' && manual.status === 0, 'manual ' + manual)
check(refused instanceof TypeError, 'redirect error resolved')
check(plain && plain.status === 200 && plain.type === 'basic', 'headers of a plain answer settled it ' + (plain && plain.type))`)
}

func TestMiniGameWebSocket(t *testing.T) {
	vm := netTestVM(t)
	runJS(t, vm, `var g = newG()
var WS = g.WebSocket
check(WS.CONNECTING === 0 && WS.OPEN === 1 && WS.CLOSING === 2 && WS.CLOSED === 3, 'static states')
var bad = null
try { new WS('https://example.com') } catch (e) { bad = e }
check(bad && bad.name === 'SyntaxError', 'an http URL was taken')
var ws = new WS('wss://example.com/s', 'p1')
var s = socks[0]
check(ws.OPEN === 1 && ws.readyState === 0 && ws.binaryType === 'arraybuffer' && ws.protocol === '', 'initial state')
check(s.o.url === 'wss://example.com/s' && s.o.protocols.join() === 'p1', 'connect options ' + JSON.stringify(s.o))
var early = null
try { ws.send('x') } catch (e) { early = e }
check(early && early.name === 'InvalidStateError', 'send while connecting')
var log = []
ws.onopen = function (e) { log.push('open:' + e.type) }
ws.addEventListener('open', function () { log.push('listener') })
ws.addEventListener('message', function () { log.push('once') }, { once: true })
ws.onmessage = function (e) { log.push(typeof e.data === 'string' ? 'text:' + e.data : 'bin:' + bytes(e.data)) }
ws.onclose = function (e) { log.push('close:' + e.code + ':' + e.reason + ':' + e.wasClean) }
s.task.h.onOpen({ header: { 'Sec-WebSocket-Protocol': 'p1' } })
check(ws.readyState === 1 && ws.protocol === 'p1', 'open ' + ws.readyState + ' ' + ws.protocol)
s.task.h.onMessage({ data: 'hi' })
s.task.h.onMessage({ data: buf([1, 2]) })
ws.send('text')
ws.send(new Uint8Array([7, 8, 9, 10]).subarray(1, 3))
ws.send(buf([5]))
check(s.task.sent[0] === 'text' && bytes(s.task.sent[1]) === '8,9' && s.task.sent[1] instanceof ArrayBuffer && bytes(s.task.sent[2]) === '5', 'sent')
var badCode = null
try { ws.close(1001) } catch (e) { badCode = e }
check(badCode && badCode.name === 'InvalidAccessError', 'close took 1001')
ws.close(4000, 'bye')
check(ws.readyState === 2 && s.task.closed[0].code === 4000 && s.task.closed[0].reason === 'bye', 'close ' + JSON.stringify(s.task.closed))
ws.close()
check(s.task.closed.length === 1, 'closed twice')
s.task.h.onClose({ code: 4000, reason: 'bye' })
s.task.h.onClose({ code: 4000, reason: 'bye' })
check(ws.readyState === 3, 'not closed')
check(log.join('|') === 'open:open|listener|text:hi|once|bin:1,2|close:4000:bye:true', 'events ' + log.join('|'))`)
}

func TestMiniGameWebSocketErrorCloses(t *testing.T) {
	vm := netTestVM(t)
	runJS(t, vm, `var g = newG()
var log = []
var ws = new g.WebSocket('wss://not-allowed.example/', ['a', 'b'])
check(socks[0].o.protocols.join() === 'a,b', 'protocols')
ws.onerror = function (e) { log.push('error:' + e.message) }
ws.onclose = function (e) { log.push('close:' + e.code + ':' + e.wasClean) }
socks[0].task.h.onError({ errMsg: 'connectSocket:fail url not in domain list' })
socks[0].task.h.onError({ errMsg: 'again' })
flush()
socks[0].task.h.onClose({ code: 1000, reason: '' })
check(ws.readyState === 3, 'not closed')
check(log.join('|') === 'error:connectSocket:fail url not in domain list|close:1006:false', 'events ' + log.join('|'))
var ws2 = new g.WebSocket('wss://example.com/')
var log2 = []
ws2.onclose = function (e) { log2.push(e.code) }
socks[1].task.h.onError({ errMsg: 'x' })
socks[1].task.h.onClose({ code: 1011, reason: 'server' })
flush()
check(log2.join() === '1011', 'a reported close lost to the synthesized one ' + log2.join())
var ws3 = new g.WebSocket('wss://example.com/')
var log3 = []
ws3.onerror = function () { log3.push('error') }
ws3.onclose = function (e) { log3.push(e.code) }
socks[2].o.fail({ errMsg: 'connectSocket:fail too many sockets' })
flush()
check(log3.join() === 'error,1006', 'a failed connect ' + log3.join())`)
}

func TestMiniGameRuntimeInstallsNetwork(t *testing.T) {
	vm := runRandomModule(t)
	loadMiniGameRuntime(t, vm)
	runJS(t, vm, `var host = {
  api: { request() {}, connectSocket() {} }, screen: { width: 0, height: 0 },
  subpackages() { return [] }, exists() { return false },
  loadSubpackage() { return Promise.resolve() },
  instantiate() { return Promise.resolve({ instance: {} }) },
  device() { return { width: 1, height: 1, pixelRatio: 1 } },
  measure() { return 0 }, measureMetrics() { return null },
  random: random.hostSource({ getRandomValues(o) { o.success({ randomValues: new Uint8Array(o.length).fill(7).buffer }) } }),
  setTimeout() { return 1 }, clearTimeout() {},
  requestFrame() { return 1 }, cancelFrame() {},
  on() {},
}
minigame.start(host)`)
	runJS(t, vm, `var g = window.g
check(g && typeof g.fetch === 'function' && typeof g.Headers === 'function' && typeof g.AbortController === 'function' && typeof g.WebSocket === 'function', 'the network is not on g before Go runs')`)
}
