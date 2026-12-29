import { useCallback, useEffect, useRef, useState } from 'react'
import { api, Refusal, type Item, type Order } from '../api'
import type { Words } from '../i18n/words'
import { withReads } from '../offline/reads'
import { isEpisode } from '../reader/episodes'
import { putOff } from '../reader/place'

/** A list the server gives by pages. */
type Part = { items: Item[]; next?: string; order?: Order; upTo?: number }
/** What was half heard, what nobody started, and what was put off: they are in no list of articles. */
export type Area = { half: Item[]; fresh: Part; later: Item[] }

const none: Part = { items: [] }

/** What the first page of the podcasts shows of its lists. An episode put off or brought back while the page is
 * open changes place at once, and one that was heard or skipped leaves; one just started stays where it is. */
export function shownOf({ half, fresh, later }: Area, playing?: number) {
  const all = [...half, ...fresh.items, ...later]
  const here = (i: Item) => !putOff(i) && !i.read
  const begun = (i: Item) => !!i.position
  const on = half.filter((i) => here(i) && begun(i))
  // The one in the player is the one to go on with: never two episodes ready to play on one page.
  const [front, ...started] = [...on.filter((i) => i.id === playing), ...on.filter((i) => i.id !== playing)]
  const isNew = [...half.filter((i) => !begun(i)), ...fresh.items, ...later].filter(here).sort(byDate)
  return {
    /** The one to go on with, or the newest. */
    front: front ?? isNew[0],
    started,
    fresh: front ? isNew : isNew.slice(1),
    later: all.filter((i) => putOff(i) && !i.read),
  }
}
const byDate = (a: Item, b: Item) => Date.parse(b.published) - Date.parse(a.published)

/** The episodes of the podcasts' pages: at is '' on the first one, the source of a podcast on its own, and undefined
 * elsewhere. They are read again each time a page is come to, and not while an episode is open over it. */
export function usePodcasts(at: string | undefined, words: Words) {
  const [area, setArea] = useState<Area>()
  const [show, setShow] = useState<Part & { of: string }>()
  const [found, setFound] = useState<Part & { q: string }>()
  const [typed, setTyped] = useState<string>() // undefined while nothing is searched
  const [problem, setProblem] = useState('')
  const turns = useRef({ page: 0, found: 0 })
  const q = typed?.trim() ?? ''

  /** Does the reading, of a page or of what is searched, and leaves out an answer that comes after another was asked for. */
  const read = useCallback(
    async <T>(of: 'page' | 'found', ask: () => Promise<T>, put: (t: T) => void) => {
      const mine = ++turns.current[of]
      try {
        const t = await ask()
        if (turns.current[of] !== mine) return
        put(t)
        setProblem('')
      } catch (e) {
        if (turns.current[of] === mine) setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
      }
    },
    [words.offline],
  )
  const load = useCallback(async () => {
    if (at === undefined) return
    if (at)
      return read(
        'page',
        () => page({ show: 'all', source: at }),
        (p) => setShow({ ...p, of: at }),
      )
    return read(
      'page',
      () =>
        Promise.all([
          page({ show: 'listening' }),
          page({ show: 'episodes' }),
          page({ show: 'later', q: 'kind:podcast' }),
          api.halfway().catch(() => ({ items: [] as Item[] })), // it only says which was heard last
        ]),
      ([half, fresh, later, halfway]) => {
        const last = halfway.items.find(isEpisode)?.id
        const first = half.items.filter((i) => i.id === last)
        setArea({ half: [...first, ...half.items.filter((i) => i.id !== last)], fresh, later: later.items })
      },
    )
  }, [at, read])
  useEffect(() => {
    // oxlint-disable-next-line react/set-state-in-effect
    void load()
  }, [load])

  useEffect(() => {
    if (!q || at !== '') return
    const t = setTimeout(
      () =>
        void read(
          'found',
          () => page({ show: 'all', q: `kind:podcast ${q}` }),
          (p) => setFound({ ...p, q }),
        ),
      250,
    )
    return () => clearTimeout(t)
  }, [q, at, read])

  const more = (of: 'page' | 'found', was: Part, ask: Parameters<typeof page>[0], put: (p: Part) => void) =>
    was.next
      ? () =>
          void read(
            of,
            () => page({ ...ask, before: was.next }),
            (p) => put({ ...p, items: [...was.items, ...p.items] }),
          )
      : undefined
  const shown = show && show.of === at ? show : undefined
  return {
    /** Every episode at hand. */
    items: [
      ...(area ? [...area.half, ...area.fresh.items, ...area.later] : []),
      ...(show?.items ?? []),
      ...(found?.items ?? []),
    ],
    /** Nothing yet while it loads. */
    area,
    moreFresh: area && more('page', area.fresh, { show: 'episodes' }, (fresh) => setArea({ ...area, fresh })),
    /** The episodes of the podcast shown. */
    show: shown,
    moreOfShow: shown && more('page', shown, { show: 'all', source: at }, (p) => setShow({ ...p, of: shown.of })),
    typed,
    setTyped,
    found: found?.q === q && q ? found : undefined,
    moreFound:
      found &&
      more('found', found, { show: 'all', q: `kind:podcast ${found.q}` }, (p) => setFound({ ...p, q: found.q })),
    problem,
    reload: load,
    /** The same lists with something changed in an episode. */
    change: (set: (list: Item[]) => Item[]) => {
      const part = <T extends Part>(p?: T) => p && { ...p, items: set(p.items) }
      setArea((a) => a && { half: set(a.half), fresh: part(a.fresh) ?? none, later: set(a.later) })
      setShow(part)
      setFound(part)
    },
  }
}

async function page(ask: Parameters<typeof api.items>[0]): Promise<Part> {
  const { items, next, order, upTo } = await api.items(ask)
  return { items: withReads(items), next, order, upTo }
}

export type Podcasts = ReturnType<typeof usePodcasts>
