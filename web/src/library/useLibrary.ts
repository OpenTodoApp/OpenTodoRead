import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { api, Refusal, type Item, type Kept, type Listed } from '../api'
import type { Words } from '../i18n/words'
import { withReads } from '../offline/reads'
import { isEpisode } from '../reader/episodes'
import type { Narrow } from '../reader/Narrow'
import type { Tab } from '../reader/route'

type Found = { key: string; items: Item[]; kept: Kept[]; next?: string }

/** The articles of the part of the library shown, or what a search finds in all of it. They are read again each time the
 * library, another part, another filter or another search is come to; until then what the person moves stays in its row. tab is undefined
 * while the library is not what is shown. */
export function useLibrary(tab: Tab | undefined, narrow: Narrow, words: Words) {
  const [typed, setTyped] = useState('')
  const [q, setQ] = useState('')
  const [found, setFound] = useState<Found>()
  const [problem, setProblem] = useState('')
  useEffect(() => {
    const t = setTimeout(() => setQ(typed.trim()), 250)
    return () => clearTimeout(t)
  }, [typed])

  // The list shown, by its name; a search is of every article, and the filters stay on it.
  const narrowed = Object.values(narrow).some(Boolean)
  const key = JSON.stringify({
    show: q ? 'all' : (tab ?? 'recent'),
    ...(q && { q }),
    ...narrow,
    // Not the one remembered for a source.
    ...(narrowed && { order: 'newest' }),
  })
  const last = useRef(0)
  const load = useCallback(
    async (before?: string) => {
      const turn = ++last.current
      try {
        const of = JSON.parse(key) as Listed
        const [r, k] = await Promise.all([
          api.items({ ...of, before }),
          // What is kept is found by its highlights and notes too, and may be no article: so it has no source.
          of.q && !narrowed && !before ? api.memory({ q: of.q }) : undefined,
        ])
        if (last.current !== turn) return
        const items = withReads(r.items)
        setFound((was) =>
          before && was?.key === key
            ? { ...was, items: [...was.items, ...items], next: r.next }
            : { key, items, kept: k?.kept ?? [], next: r.next },
        )
        setProblem('')
      } catch (e) {
        if (last.current === turn) setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
      }
    },
    [key, narrowed, words.offline],
  )
  const shown = !!tab && (tab !== 'kept' || !!q)
  useEffect(() => {
    // oxlint-disable-next-line react/set-state-in-effect
    if (shown) void load()
  }, [shown, load])

  const at = found?.key === key ? found : undefined
  // A search finds episodes too, which have their own part at the end (LibraryPage): the keys go down them in that order.
  const items = useMemo(() => {
    const all = at?.items ?? none
    return q ? [...all.filter((i) => !isEpisode(i)), ...all.filter(isEpisode)] : all
  }, [at, q])
  return {
    typed,
    setTyped,
    /** The words the list is of. */
    q,
    /** The list, as the server is asked for it. */
    of: useMemo(() => JSON.parse(key) as Listed, [key]),
    narrow,
    items,
    /** What is kept and is not among the articles found. */
    kept: at?.kept.filter((k) => !items.some((i) => i.id === k.itemId)) ?? [],
    loaded: !!at,
    problem,
    hasMore: !!at?.next,
    more: () => load(at?.next),
    reload: () => (shown ? load() : Promise.resolve()),
    /** The same list with something changed in an article. */
    setItems: (change: (list: Item[]) => Item[]) => setFound((f) => f && { ...f, items: change(f.items) }),
  }
}
const none: Item[] = []

export type Library = ReturnType<typeof useLibrary>
