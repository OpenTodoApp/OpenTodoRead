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
})()
