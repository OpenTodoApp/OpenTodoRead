import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

// public/appearance.js, as the page runs it: before everything else.
const script = readFileSync(join(import.meta.dirname, '../../public/appearance.js'), 'utf8')
const root = document.documentElement
const nord = { key: 'k', props: { '--ot-canvas': 'navy' }, bar: 'navy' }
let dark = false
let turned: (() => void)[] = []

function boot(kept?: unknown) {
  if (kept !== undefined) localStorage.setItem('otr.appearance', typeof kept === 'string' ? kept : JSON.stringify(kept))
  new Function(script)()
}
const canvas = () => root.style.getPropertyValue('--ot-canvas')
const bars = () => [...document.querySelectorAll<HTMLMetaElement>('meta[name=theme-color]')].map((m) => m.content)

beforeEach(() => {
  dark = false
  turned = []
  vi.stubGlobal('matchMedia', () => ({
    get matches() {
      return dark
    },
    addEventListener: (_: string, f: () => void) => turned.push(f),
  }))
  document.head.innerHTML =
    '<meta name="theme-color" content="white" media="(prefers-color-scheme: light)"><meta name="theme-color" content="black" media="(prefers-color-scheme: dark)">'
})
afterEach(() => {
  localStorage.clear()
  root.removeAttribute('data-theme')
  root.removeAttribute('style')
  vi.unstubAllGlobals()
})

describe('appearance.js', () => {
  it('leaves OpenTodo’s look when nothing is kept, or what is kept is broken', () => {
    boot()
    boot('{broken')
    expect(root.hasAttribute('data-theme')).toBe(false)
    expect(canvas()).toBe('')
    expect(bars()).toEqual(['white', 'black'])
  })

  it('shows the theme of the night when the device turns dark, and not by day', () => {
    boot({ mode: 'system', dark: nord })
    expect(canvas()).toBe('')
    expect(bars()).toEqual(['white', 'navy'])
    dark = true
    turned.forEach((f) => f())
    expect(canvas()).toBe('navy')
    expect(root.hasAttribute('data-theme')).toBe(false)
  })

  it('keeps a fixed mode whatever the device does, also in the browser’s bar', () => {
    boot({ mode: 'dark', dark: nord })
    expect(root.dataset.theme).toBe('dark')
    expect(canvas()).toBe('navy')
    expect(bars()).toEqual(['navy', 'navy'])
    window.otrAppearance!({ mode: 'light', dark: nord })
    expect(root.dataset.theme).toBe('light')
    expect(canvas()).toBe('')
    expect(bars()).toEqual(['white', 'white'])
  })

  it('goes back to OpenTodo’s look when it is given nothing', () => {
    boot({ mode: 'dark', dark: nord })
    window.otrAppearance!(null)
    expect(root.hasAttribute('data-theme')).toBe(false)
    expect(canvas()).toBe('')
    expect(bars()).toEqual(['white', 'black'])
  })
})
