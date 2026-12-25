import { afterEach, expect, it, vi } from 'vitest'

const viewport = () => document.querySelector('meta[name="viewport"]')!.getAttribute('content')
const stopped = () => document.documentElement.hasAttribute('data-no-zoom')

async function start() {
  vi.resetModules()
  document.head.innerHTML = '<meta name="viewport" content="width=device-width">'
  return import('./zoom')
}

afterEach(() => {
  localStorage.clear()
  vi.unstubAllGlobals()
  delete window.ReadApp
})

it('zooms in a browser, as any page', async () => {
  await start()
  expect(stopped()).toBe(false)
  expect(viewport()).not.toContain('user-scalable')
})

it('does not zoom in the phone apps or from the home screen', async () => {
  window.ReadApp = { postMessage: () => {} }
  await start()
  expect(stopped()).toBe(true)
  expect(viewport()).toContain('user-scalable=no')
  delete window.ReadApp
  vi.stubGlobal('matchMedia', (q: string) => ({ matches: q.includes('standalone') }))
  await start()
  expect(stopped()).toBe(true)
})

it("keeps the person's choice over the usual", async () => {
  window.ReadApp = { postMessage: () => {} }
  const { setZoom } = await start()
  setZoom(true)
  expect(stopped()).toBe(false)
  expect(viewport()).not.toContain('user-scalable')
  await start()
  expect(stopped()).toBe(false)
})
