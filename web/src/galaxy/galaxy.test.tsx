import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Galaxy } from '../api'
import { en } from '../i18n/words'
import { LayOn } from '../tables/laying'
import { forgetGalaxy, GalaxyPage } from './GalaxyPage'
import { sampleFollowed, sampleGalaxy, sampleWorlds } from './sample'
import {
  around,
  between,
  colours,
  fitted,
  groupsOf,
  growing,
  huesOf,
  inside,
  isOf,
  middles,
  sameTheme,
  towards,
  toView,
  under,
  whole,
  wrapped,
  zoomed,
  type Label,
} from './sky'
import { edgesOf, twins, universeOf, worldGroups } from './worlds'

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
    const label = (id: number, x: number): Label => ({
      id: `${id}`,
      x,
      y: 100,
      w: 100,
      h: 16,
      text: 'a',
      kind: 'group',
    })
    const placed = fitted([label(1, 200), label(2, 250), label(3, 400)], size)
    expect(placed.map((l) => l.id)).toEqual(['1', '2', '3'])
    expect(placed[1].y).not.toBe(placed[0].y) // a theme's name steps aside
    const cards = [label(1, 200), label(2, 250), label(3, 400)].map((l) => ({ ...l, kind: 'card' as const }))
    expect(fitted(cards, size).map((l) => l.id)).toEqual(['1', '3'])
    expect(fitted([label(1, 10)], size)[0].x).toBe(58)
    // A card goes above its star rather than over another, and is never cut.
    expect(fitted([cards[0], { ...cards[1], or: 60 }], size)[1].y).toBe(60)
    expect(fitted([{ ...cards[0], y: 595 }], size)).toEqual([])
  })

  it('goes to the star in the way of an arrow', () => {
    const at = (id: number, x: number, y: number) => ({ ...g.stars[0], id, x, y })
    const [here, right, aside, left] = [at(1, 0, 0), at(2, 0.3, 0.05), at(3, 0.1, 0.5), at(4, -0.2, 0)]
    const all = [here, right, aside, left]
    expect(towards(all, here, [1, 0], () => true)).toBe(right)
    expect(towards(all, here, [0, 1], () => true)).toBe(aside)
    expect(towards(all, here, [1, 0], (s) => s !== right)).toBeUndefined()
  })

  it('knows what a line was drawn around', () => {
    const line = [
      { x: 0, y: 0 },
      { x: 10, y: 0 },
      { x: 10, y: 10 },
      { x: 5, y: 2 },
      { x: 0, y: 10 },
    ]
    expect(inside(line, { x: 2, y: 2 })).toBe(true)
    expect(inside(line, { x: 5, y: 8 })).toBe(false)
  })

  it('groups and colours the stars by collection', () => {
    const groups = groupsOf(g, 'collection')
    expect(groups.map((o) => o.name)).toContain('Tecnologia')
    const tech = groups.find((o) => o.id === 'Tecnologia')!
    expect(tech.inside.map((o) => o.name).sort()).toEqual(['Cervello', 'Database'])
    expect(tech.articles).toBe(tech.inside.reduce((n, o) => n + o.articles, 0))
    const hues = colours(g, 'collection', groups)
    const filed = g.stars.filter((s) => s.collections)
    expect(hues.size).toBe(filed.length)
    expect(hues.get(filed.find((s) => isOf(s, 'collection', 'Tecnologia'))!.id)).toBe(tech.hue)
  })

  it('writes a title on two lines, and cuts the rest', () => {
    const measure = (t: string) => t.length
    expect(wrapped('one two three', 7, 2, measure)).toEqual(['one two', 'three'])
    expect(wrapped('one two three four five', 7, 2, measure)).toEqual(['one two', 'three…'])
    expect(wrapped('incomprehensible', 7, 2, measure)).toEqual(['incomp…'])
  })

  it('says which themes grow', () => {
    expect([...growing(g.themes)]).toEqual([3])
  })
})

describe('the sources as worlds', () => {
  const { galaxy, worlds } = sampleWorlds()
  const sky = universeOf(galaxy, worlds)

  it('puts each star in its source, and none outside it', () => {
    expect(sky.stars).toHaveLength(galaxy.stars.length)
    const by = new Map(worlds.sources.map((s) => [s.id, s]))
    for (const s of sky.stars) {
      const at = by.get(s.sourceId!)!
      expect(Math.hypot(s.x - at.x, s.y - at.y)).toBeLessThanOrEqual(at.size)
    }
  })

  it('leaves out what is of no source', () => {
    const lost = { ...galaxy, stars: galaxy.stars.map((s, i) => (i ? s : { ...s, sourceId: undefined })) }
    expect(universeOf(lost, worlds).stars).toHaveLength(galaxy.stars.length - 1)
  })

  it('lists the sources, the largest first, in the colour of what they write about most', () => {
    const groups = worldGroups(sky, worlds, new Map([[2, 'teal']]))
    expect(groups.map((g) => g.articles)).toEqual(groups.map((g) => g.articles).sort((a, b) => b - a))
    expect(groups.find((g) => g.name === 'Query Weekly')!.hue).toBe('teal')
    expect(groups.at(-1)).toMatchObject({ name: 'Diario di bordo', articles: 0, unread: 0, hue: 'slate' })
  })

  it('names a pair with the same news once, from the one with less of its own', () => {
    const pairs = twins(worlds)
    expect(pairs).toHaveLength(1)
    expect(pairs[0]).toMatchObject({ of: { name: 'Orbita' }, in: { name: 'Cielo Alto' } })
  })

  it('looks at all of some worlds', () => {
    expect(edgesOf([{ x: 1, y: 2, size: 0.5 }])).toEqual([
      { x: 0.5, y: 1.5 },
      { x: 1.5, y: 2.5 },
    ])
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

  function open(
    answer: () => Partial<Galaxy>,
    opened: number[] = [],
    more: Partial<Parameters<typeof GalaxyPage>[0]> = {},
    wrap: (page: ReactNode) => ReactNode = (page) => page,
  ) {
    const calls: string[] = []
    vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
      calls.push(`${init.method ?? 'GET'} ${url}${init.body ? ` ${String(init.body)}` : ''}`)
      if (url.endsWith('/undo')) return new Response(null, { status: 204 })
      const body = url.includes('/search')
        ? { stars: [3, 1, 999] }
        : url.endsWith('/galaxy')
          ? answer()
          : url.includes('/galaxy/sources')
            ? sampleWorlds().worlds
            : url.includes('/v1/sources')
              ? { sources: sampleFollowed(sampleWorlds().worlds) }
              : url.includes('/articles')
                ? { items: [] }
                : url.includes('/close')
                  ? {
                      articles: sampleGalaxy()
                        .stars.filter((s) => s.theme === 6 && !s.collections)
                        .slice(0, 2),
                    }
                  : { changed: 1, undo: 'last' }
      return new Response(JSON.stringify(body), { status: 200 })
    })
    render(
      wrap(
        <GalaxyPage
          words={en}
          lang="en"
          onOpenItem={(id) => opened.push(id)}
          onOpenKept={(id) => opened.push(-id)}
          collections={['Spazio']}
          onList={() => {}}
          onPicking={() => {}}
          onChanged={() => {}}
          onMenu={() => {}}
          onOut={() => {}}
          {...more}
        />,
      ),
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
    expect(screen.getByRole('radio', { name: 'Themes' })).toBeTruthy()
  })

  const sent = (calls: string[], what: RegExp) => waitFor(() => expect(calls.some((c) => what.test(c))).toBe(true))

  it('marks a theme read, and has it back', async () => {
    const calls = open(sampleGalaxy)
    fireEvent.click(await screen.findByRole('button', { name: /^Musica/ }))
    fireEvent.click(screen.getByRole('button', { name: /^Mark \d+ as read$/ }))
    await sent(calls, /items\/bulk .*"do":"read"/)
    fireEvent.click(await screen.findByRole('button', { name: 'Undo' }))
    await sent(calls, /items\/bulk\/undo .*"last"/)
    expect(await screen.findByRole('button', { name: /^Mark \d+ as read$/ })).toBeTruthy()
  })

  it('makes a collection of a theme', async () => {
    const calls = open(sampleGalaxy)
    fireEvent.click(await screen.findByRole('button', { name: /^Musica/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Make a collection' }))
    expect(screen.getByRole<HTMLInputElement>('textbox', { name: en.collectionName }).value).toBe('Musica')
    fireEvent.click(screen.getByRole('button', { name: en.add }))
    await sent(calls, /items\/bulk .*"do":"label","label":"Musica"/)
    expect(await screen.findByText('1 article in “Musica”')).toBeTruthy()
  })

  it('shows the collections, and adds what is close to one', async () => {
    const calls = open(sampleGalaxy)
    fireEvent.click(await screen.findByRole('radio', { name: 'Collections' }))
    expect(screen.getByRole('button', { name: /^In no collection/ })).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: /^Tecnologia/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Cervello' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Add these 2' }))
    await sent(calls, /items\/bulk .*"label":"Tecnologia\/Cervello"/)
    await waitFor(() => expect(screen.queryByRole('heading', { name: 'Close to it' })).toBeNull())
  })

  it('says what stands out among the sources, and where to begin', async () => {
    const begun: string[] = []
    open(() => sampleWorlds().galaxy, [], { onStart: (id) => begun.push(id), onSubject: (q) => begun.push(q) })
    fireEvent.click(await screen.findByRole('radio', { name: 'Sources' }))
    expect(await screen.findByRole('button', { name: /^Orbita · Cielo Alto/ })).toBeTruthy()
    expect(screen.getByRole('button', { name: /^Case\s*Only Case sul lago · 14 kept/ })).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Search the web for sources on Case' }))
    fireEvent.click(screen.getByRole('button', { name: 'Storia' }))
    expect(begun).toEqual(['Case', 'history'])
  })

  it('moves a source to a folder, and back', async () => {
    const calls = open(() => sampleWorlds().galaxy)
    fireEvent.click(await screen.findByRole('radio', { name: 'Sources' }))
    fireEvent.click(await screen.findByRole('button', { name: /^Maree/ }))
    expect(screen.getByRole('heading', { name: 'Maree' })).toBeTruthy()
    fireEvent.change(screen.getByRole('combobox', { name: 'Move to' }), { target: { value: 'Spazio' } })
    await sent(calls, /sources\/bulk .*"ids":\["s6"\],"folder":"Spazio"/)
    fireEvent.click(await screen.findByRole('button', { name: 'Undo' }))
    await sent(calls, /sources\/bulk .*"ids":\["s6"\],"folder":"Natura"/)
  })

  it('unfollows the pair chosen, after asking once more', async () => {
    const calls = open(() => sampleWorlds().galaxy)
    fireEvent.click(await screen.findByRole('radio', { name: 'Sources' }))
    fireEvent.click(await screen.findByRole('button', { name: /^Orbita · Cielo Alto/ }))
    const bar = within(screen.getByRole('toolbar', { name: '2 selected' }))
    fireEvent.click(bar.getByRole('button', { name: en.unfollowN(2) }))
    expect(calls.some((c) => c.includes('unfollow'))).toBe(false)
    fireEvent.click(bar.getByRole('button', { name: en.unfollowNSure(2) }))
    await sent(calls, /sources\/bulk .*"unfollow":true/)
    await waitFor(() => expect(screen.queryByRole('toolbar', { name: '2 selected' })).toBeNull())
    expect(screen.queryByRole('button', { name: 'Undo' })).toBeNull()
  })

  it('selects a whole theme, and decides for all of it', async () => {
    const calls = open(sampleGalaxy)
    fireEvent.click(await screen.findByRole('button', { name: /^Musica/ }))
    fireEvent.click(screen.getByRole('button', { name: en.many.all }))
    expect(screen.getByText('45 selected')).toBeTruthy()
    fireEvent.click(screen.getAllByRole('checkbox')[0])
    expect(screen.getByText('44 selected')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.skip }))
    await sent(calls, /items\/bulk .*"do":"skip"/)
    await waitFor(() => expect(screen.queryByRole('toolbar', { name: en.many.bar })).toBeNull())
  })

  it('lays the stars chosen on a table', async () => {
    const laid = vi.fn()
    open(sampleGalaxy, [], {}, (page) => <LayOn value={laid}>{page}</LayOn>)
    fireEvent.click(await screen.findByRole('button', { name: /^Musica/ }))
    fireEvent.click(screen.getByRole('button', { name: en.many.all }))
    fireEvent.click(screen.getByRole('button', { name: en.tables.lay }))
    expect(laid.mock.calls[0][0].what.items).toHaveLength(45)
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
