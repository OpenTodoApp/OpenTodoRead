// How the app looks, before its first paint and after (OpenSpec capability themes): the one place that applies a theme.
// A classic file of its own, as the policy forbids inline scripts. src/theme/appearance.ts keeps on the device the mode
// and the properties of each side's theme, already derived; here they are set one by one on the page's root, where a
// value can only be a value. Without a theme the stylesheet is OpenTodo's look.
;(function () {
  var KEY = 'otr.appearance'
  var root = document.documentElement
  var night = window.matchMedia('(prefers-color-scheme: dark)')
  // The browser's bar has one element for each side of the device; `own` is the colour of OpenTodo's look.
  var bars = Array.from(document.querySelectorAll('meta[name="theme-color"]'), function (el) {
    return { el: el, own: el.content, side: /dark/.test(el.getAttribute('media')) ? 'dark' : 'light' }
  })
  var look = {}
  var set = []

  function apply() {
    var fixed = look.mode === 'light' || look.mode === 'dark'
    var side = fixed ? look.mode : night.matches ? 'dark' : 'light'
    if (fixed) root.setAttribute('data-theme', side)
    else root.removeAttribute('data-theme')

    set.forEach(function (name) {
      root.style.removeProperty(name)
    })
    var props = (look[side] && look[side].props) || {}
    set = Object.keys(props)
    set.forEach(function (name) {
      root.style.setProperty(name, props[name])
    })

    bars.forEach(function (bar) {
      var shown = fixed ? side : bar.side
      var theme = look[shown] && look[shown].bar
      bar.el.content =
        theme ||
        bars.find(function (one) {
          return one.side === shown
        }).own
    })
    tellApp()
  }

  // The phone apps colour the room of the status bar like the page's canvas, and choose its icons on it (the bridge's
  // `bars`, src/appShell.ts). In a browser there is no app and nothing is sent; the same colour is told only once.
  var told = ''
  function tellApp() {
    var android = window.ReadApp
    var ios = window.webkit && window.webkit.messageHandlers && window.webkit.messageHandlers.readApp
    if ((!android && !ios) || !document.body) return
    var color = hex(getComputedStyle(document.body).backgroundColor)
    if (!color || color === told) return
    told = color
    var message = { v: 1, kind: 'bars', color: color }
    try {
      if (android) android.postMessage(JSON.stringify(message))
      else ios.postMessage(message)
    } catch {
      told = '' // the app went away: the next change tries again
    }
  }

  // Any colour the page computes (rgb, oklch, color()) as #rrggbb: a canvas pixel reads it, else rgb() is read by hand.
  function hex(css) {
    var rgb
    try {
      var pen = document.createElement('canvas').getContext('2d', { willReadFrequently: true })
      pen.fillStyle = css
      pen.fillRect(0, 0, 1, 1)
      var px = pen.getImageData(0, 0, 1, 1).data
      if (px[3] === 255) rgb = [px[0], px[1], px[2]]
    } catch {
      var n = /^rgba?\(\s*(\d+)[,\s]+(\d+)[,\s]+(\d+)\s*(?:[,/]\s*1\s*)?\)$/.exec(css || '')
      if (n) rgb = [+n[1], +n[2], +n[3]]
    }
    if (!rgb) return ''
    return (
      '#' +
      rgb
        .map(function (c) {
          return ('0' + c.toString(16)).slice(-2)
        })
        .join('')
    )
  }

  function read() {
    try {
      look = JSON.parse(localStorage.getItem(KEY)) || {}
    } catch {
      look = {} // no storage, or not ours: OpenTodo's look
    }
    apply()
  }

  window.otrAppearance = function (next) {
    look = next || {}
    apply()
  }
  night.addEventListener('change', apply)
  window.addEventListener('storage', function (event) {
    if (event.key === KEY || event.key === null) read()
  })
  read()
  document.addEventListener('DOMContentLoaded', tellApp)
  window.addEventListener('load', tellApp)
})()
