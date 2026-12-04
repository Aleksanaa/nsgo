// The canvas nodes canvas views draw on. A WeChat canvas view's component hands its <canvas type="2d"> node here, and Go draws each change of the view's drawing straight into the node's 2D context (internal/platform/miniprogram's drawCanvas), so only the canvas's placement goes through setData.
'use strict'

const nodes = new Map()
let attached = null

// listen has attached(id) called as each node arrives: the runtime tells Go, which draws on it.
function listen(fn) {
  attached = fn
}

function attach(id, canvas) {
  if (!canvas || typeof canvas.getContext !== 'function') return false
  nodes.set(id, canvas)
  if (attached) attached(id)
  return true
}

function detach(id, canvas) {
  if (nodes.get(id) === canvas) nodes.delete(id)
}

function node(id) {
  return nodes.get(id) || null
}

function clear() {
  nodes.clear()
  attached = null
}

module.exports = { listen, attach, detach, node, clear }
