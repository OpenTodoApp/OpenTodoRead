import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Galaxy } from '../api'
import { en } from '../i18n/words'
import { forgetGalaxy, GalaxyPage } from './GalaxyPage'
import { sampleGalaxy } from './sample'
import {
  around,
  between,
  fitted,
  growing,
  huesOf,
  middles,
  sameTheme,
  toView,
  under,
  whole,
  zoomed,
  type Label,
} from './sky'

const size = { w: 800, h: 600 }

describe('the look', () => {
  it('keeps what is under the pointer there while it zooms', () => {
    const at = { x: 200, y: 500 }
    const a = whole(size)
    const b = zoomed(a, size, 2, at)
    expect(b.zoom).toBeCloseTo(a.zoom * 2)
    const point = { x: a.x + (at.x - 400) / a.zoom, y: a.y + (at.y - 300) / a.zoom }
    expect(toView(b, size, point).x).toBeCloseTo(at.x)
    expect(toView(b, size, point).y).toBeCloseTo(at.y)
  })

  it('stops at its limits', () => {
    let l = whole(size)
    for (let i = 0; i < 50; i++) l = zoomed(l, size, 3)
    expect(l.zoom).toBeLessThanOrEqual(whole(size).zoom * 40)
    for (let i = 0; i < 50; i++) l = zoomed(l, size, 0.2)
    expect(l.zoom).toBeGreaterThan(0)
  })

  it('shows all the stars asked for, and flies from one look to another', () => {
    const stars = [
      { x: 0.2, y: 0.1 },
      { x: 0.6, y: 0.3 },
    ]
    const l = around(stars, size)
    for (const s of stars) {
      const v = toView(l, size, s)
      expect(v.x > 0 && v.x < 800 && v.y > 0 && v.y < 600).toBe(true)
    }
    expect(between(whole(size), l, 0)).toEqual(whole(size))
    expect(between(whole(size), l, 1).x).toBeCloseTo(l.x)
    expect(between(l, { ...l, x: 1 }, 0.5).x).toBeCloseTo((l.x + 1) / 2)
  })
})

describe('the map', () => {
  const g = sampleGalaxy()

  it('finds the star touched, among those that can be', () => {
    const l = whole(size)
    const s = g.stars[0]
    const at = toView(l, size, s)
    expect(under([s, g.stars[200]], l, size, at, 10, () => true)).toBe(s)
    expect(under([s], l, size, at, 10, () => false)).toBeUndefined()
    expect(under([s], l, size, { x: at.x + 30, y: at.y }, 10, () => true)).toBeUndefined()
  })

  it('gives neighbouring themes different colours', () => {
    const hues = huesOf(g, middles(g))
    expect(hues.size).toBe(7)
    expect(new Set([...hues.values()].slice(0, 6)).size).toBe(6)
  })

  it('finds a theme again in another drawing', () => {
    const swap = (t: number) => (t === 0 ? 1 : t === 1 ? 0 : t)
    const now = { ...g, stars: g.stars.map((s) => ({ ...s, theme: swap(s.theme) })) }
    expect(sameTheme(g, 0, now)).toBe(1)
    expect(sameTheme(g, null, now)).toBeNull()
    expect(sameTheme(g, 0, { ...g, stars: [] })).toBeNull()
  })

  it('writes no name over another', () => {
    const label = (id: number, x: number): Label => ({ id, x, y: 100, w: 100, h: 16, text: 'a', kind: 'theme' })
    const placed = fitted([label(1, 200), label(2, 250), label(3, 400)], size)
    expect(placed.map((l) => l.id)).toEqual([1, 2, 3])
    expect(placed[1].y).not.toBe(placed[0].y) // a theme's name steps aside
    const titles = [label(1, 200), label(2, 250), label(3, 400)].map((l) => ({ ...l, kind: 'title' as const }))
    expect(fitted(titles, size).map((l) => l.id)).toEqual([1, 3])
    expect(fitted([label(1, 10)], size)[0].x).toBe(58)
  })

  it('says which themes grow', () => {
    expect([...growing(g.themes)]).toEqual([3])
  })
})

describe('the page', () => {
  beforeEach(() => {
    vi.stubGlobal('matchMedia', () => ({ matches: true, addEventListener() {}, removeEventListener() {} }))
    vi.stubGlobal(
      'ResizeObserver',
      class {
        observe() {}
        disconnect() {}
      },
    )
  })
  afterEach(() => {
    cleanup()
    forgetGalaxy()
    vi.unstubAllGlobals()
  })

  function open(answer: () => Partial<Galaxy>, opened: number[] = []) {
    const calls: string[] = []
    vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
      calls.push(`${init.method ?? 'GET'} ${url}${init.body ? ` ${String(init.body)}` : ''}`)
      const body = url.includes('/search') ? { stars: [3, 1, 999] } : url.endsWith('/galaxy') ? answer() : { marked: 1 }
      return new Response(JSON.stringify(body), { status: 200 })
    })
    render(
      <GalaxyPage
        words={en}
        lang="en"
        onOpenItem={(id) => opened.push(id)}
        onOpenKept={(id) => opened.push(-id)}
        onChanged={() => {}}
        onMenu={() => {}}
        onOut={() => {}}
      />,
    )
    return calls
  }

  it('goes from a theme to an article and back, and opens it', async () => {
    const opened: number[] = []
    open(sampleGalaxy, opened)
    fireEvent.click(await screen.findByRole('button', { name: /^Database/ }))
    expect(screen.getByRole('heading', { name: 'Database · SQLite' })).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: /^SQLite sul telefono, dieci anni dopo\s*Il Post/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Read' }))
    expect(opened).toEqual([121])
    fireEvent.click(screen.getByRole('button', { name: 'Back' }))
    fireEvent.click(screen.getByRole('button', { name: 'Back' }))
    expect(screen.getByRole('heading', { name: 'Themes' })).toBeTruthy()
  })

  it('marks a theme read, and has it back', async () => {
    const calls = open(sampleGalaxy)
    fireEvent.click(await screen.findByRole('button', { name: /^Musica/ }))
    fireEvent.click(screen.getByRole('button', { name: /^Mark \d+ as read$/ }))
    await waitFor(() => expect(calls.some((c) => /items\/read .*"read":true/.test(c))).toBe(true))
    expect(screen.queryByRole('button', { name: /^Mark \d+ as read$/ })).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Undo' }))
    await waitFor(() => expect(calls.some((c) => /items\/read .*"read":false/.test(c))).toBe(true))
    expect(screen.getByRole('button', { name: /^Mark \d+ as read$/ })).toBeTruthy()
  })

  it('lists what a search found, best first', async () => {
    open(sampleGalaxy)
    fireEvent.change(await screen.findByRole('searchbox'), { target: { value: 'moon' } })
    expect(await screen.findByText('2 found')).toBeTruthy()
  })

  it('says when there are few articles', async () => {
    open(() => ({ state: 'few', needs: 30, themes: [], stars: [] }))
    expect(await screen.findByText(/begins with 30 articles/)).toBeTruthy()
  })
})
