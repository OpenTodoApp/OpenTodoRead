import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { useState } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { Prose } from '../memory/Prose'
import { en } from '../i18n/words'
import { arrange, drawn } from './arrange'
import { AtlasPage, type Names } from './AtlasPage'
import { once } from './NameMap'
import { showNames } from './quietNames'
import { sampleAtlas, sampleName, sampleNames } from './sample'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('where names stand', () => {
  const boxes = sampleNames.map((n) => ({ id: n.id, w: 40 + n.name.length * 8, h: 24 }))
  const apart = (size: { w: number; h: number }, centre?: number) => {
    const spots = arrange(boxes, sampleAtlas.ties, size, centre)
    const of = (id: number) => boxes.find((b) => b.id === id)!
    for (const [i, a] of spots.entries()) {
      expect(a.x - of(a.id).w / 2).toBeGreaterThanOrEqual(-0.5)
      expect(a.x + of(a.id).w / 2).toBeLessThanOrEqual(size.w + 0.5)
      for (const b of spots.slice(i + 1))
        expect(
          Math.abs(a.x - b.x) >= (of(a.id).w + of(b.id).w) / 2 - 0.5 || Math.abs(a.y - b.y) >= 24 - 0.5,
          `${a.id} over ${b.id}`,
        ).toBe(true)
    }
    return spots
  }

  it('never covers one with another, in a window and on a phone', () => {
    expect(apart({ w: 900, h: 440 })).toHaveLength(boxes.length)
    expect(apart({ w: 350, h: 416 }).length).toBeGreaterThan(8)
  })

  it('keeps the one they are around in the middle, and is always the same', () => {
    const spots = apart({ w: 800, h: 440 }, 4)
    expect(spots.find((s) => s.id === 4)).toEqual({ id: 4, x: 400, y: 220 })
    expect(apart({ w: 800, h: 440 }, 4)).toEqual(spots)
  })

  it('shows a person once, by the more important of two names', () => {
    const names = [
      { id: 1, kind: '' as const, name: 'Trump', count: 9 },
      { id: 2, kind: 'person' as const, name: 'Donald Trump', count: 8 },
      { id: 3, kind: 'place' as const, name: 'New York', count: 7 },
      { id: 4, kind: 'place' as const, name: 'York', count: 6 },
    ]
    expect(once(names).map((n) => n.id)).toEqual([1, 3, 4])
  })

  it('draws every line of the middle one, and few of the others', () => {
    const shown = new Set(sampleNames.map((n) => n.id))
    const lines = drawn(sampleAtlas.ties, shown, 2)
    expect(lines.filter((l) => l.a === 2 || l.b === 2)).toHaveLength(4)
    expect(drawn(sampleAtlas.ties, new Set([1, 3]))).toEqual([{ a: 1, b: 3, count: 11 }])
  })
})

describe('the names of an article', () => {
  const names = [
    { id: 1, kind: 'person' as const, name: 'Sam Altman', written: 'Sam Altman', others: 3 },
    { id: 2, kind: 'place' as const, name: 'York', written: 'York', others: 3 },
    { id: 3, kind: 'org' as const, name: 'Nokia', written: 'Nokia', others: 0 },
  ]

  it('marks the first mention away from links, whole words only, and leaves no trace', () => {
    const root = document.createElement('div')
    const html =
      '<h2>Sam Altman</h2><p><a href="#">Sam Altman</a> is here.</p><p>They met Sam\nAltman, and Sam Altman. Yorkshire is not York. Nokia.</p>'
    root.innerHTML = html
    const away = showNames(root, names)
    expect([...root.querySelectorAll('[data-name]')].map((e) => e.textContent)).toEqual(['Sam\nAltman', 'York'])
    expect(root.querySelector('h2 span, a span')).toBeNull()
    away()
    expect(root.innerHTML).toBe(html)
    expect(root.querySelectorAll('p')[1].childNodes).toHaveLength(1)
  })

  it('leaves alone a name of unknown kind, and one that a link beside it says', () => {
    const root = document.createElement('div')
    root.innerHTML = '<p>York, says the <a href="#">York paper</a>.</p><p>GUI</p>'
    showNames(root, [names[1], { id: 4, kind: '', name: 'GUI', written: 'GUI', others: 3 }])
    expect(root.querySelector('[data-name]')).toBeNull()
  })

  it('opens one when it is pressed, also inside a highlighted text', () => {
    const onName = vi.fn()
    const marks = [{ id: 5, quote: 'met Sam', at: 4, createdAt: '', keptId: 1 }]
    const { container, rerender } = render(
      <Prose words={en} html="<p>They met Sam Altman in York.</p>" cite="" names={names} onName={onName} />,
    )
    fireEvent.click(screen.getByText('Sam Altman'))
    expect(onName).toHaveBeenCalledWith(names[0])
    rerender(
      <Prose
        words={en}
        html="<p>They met Sam Altman in York.</p>"
        cite=""
        names={names}
        onName={onName}
        marks={marks}
      />,
    )
    expect(container.querySelector('mark')!.textContent).toBe('met Sam')
    expect([...container.querySelectorAll('[data-name]')].map((e) => e.textContent)).toEqual(['York'])
  })
})

describe('the atlas', () => {
  const asked: string[] = []
  function serve() {
    asked.length = 0
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init?: RequestInit) => {
        asked.push(`${init?.method ?? 'GET'} ${url}${init?.body ? ` ${init.body as string}` : ''}`)
        if (init?.method === 'PATCH') return new Response(null, { status: 204 })
        const answer = url.includes('/atlas/99')
          ? undefined
          : /atlas\/\d/.test(url)
            ? { name: sampleName }
            : url.includes('q=mi')
              ? { ...sampleAtlas, names: [sampleNames[11]] }
              : sampleAtlas
        return new Response(JSON.stringify(answer ?? { error: { code: 'not_found', message: '' } }), {
          status: answer ? 200 : 404,
          headers: { 'Content-Type': 'application/json' },
        })
      }),
    )
  }
  const nothing = () => {}
  const ways = { onOpen: vi.fn(), onAll: vi.fn(), onWatch: vi.fn(), onKnow: vi.fn(), onSource: vi.fn() }
  function App({ first }: { first?: number }) {
    const [id, setId] = useState(first)
    const [names, setNames] = useState<Names>(new Map())
    return (
      <AtlasPage
        {...ways}
        words={en}
        lang="en"
        id={id}
        names={names}
        setNames={setNames}
        decide={() => ({
          selected: false,
          collections: [],
          onLater: nothing,
          onCollect: async () => true,
          onSkip: nothing,
          onRead: nothing,
          onKeep: nothing,
        })}
        onName={(e) => setId(e.id)}
        onFront={() => setId(undefined)}
        onOpenKept={nothing}
        onChanged={nothing}
        onBack={nothing}
        onMenu={nothing}
        onOut={nothing}
      />
    )
  }

  it('goes from the map to a name, and finds one by its beginning', async () => {
    serve()
    render(<App />)
    const map = await screen.findByRole('list', { name: en.atlas.map })
    fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'mi' } })
    await waitFor(() =>
      expect(within(screen.getByRole('list', { name: en.atlas.names })).getAllByRole('button')).toHaveLength(1),
    )
    fireEvent.change(screen.getByRole('searchbox'), { target: { value: '' } })
    expect(map.isConnected).toBe(false)
    fireEvent.click(
      within(screen.getByRole('list', { name: en.atlas.map })).getByRole('button', { name: 'Sam Altman' }),
    )
    expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Sam Altman')
    expect(await screen.findByText(sampleName.intro!.text)).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: en.atlas.all(37) }))
    expect(ways.onAll).toHaveBeenCalled()
  })

  it('says what the person says of a name', async () => {
    serve()
    render(<App first={4} />)
    fireEvent.click(await screen.findByRole('button', { name: `${en.atlas.same}: Altman` }))
    fireEvent.click(screen.getByRole('button', { name: `${en.atlas.apart}: Samuel Altman` }))
    await waitFor(() =>
      expect(asked.filter((a) => a.startsWith('PATCH'))).toEqual([
        'PATCH /api/v1/atlas/40 {"sameAs":4}',
        'PATCH /api/v1/atlas/41 {"sameAs":0}',
      ]),
    )
  })

  it('offers back a name that was taken out', async () => {
    serve()
    render(<App first={99} />)
    fireEvent.click(await screen.findByRole('button', { name: en.undo }))
    await waitFor(() => expect(asked).toContain('PATCH /api/v1/atlas/99 {"hidden":false}'))
  })
})
