import { useCallback, useEffect, useRef, useState } from 'react'
import { api, Refusal, type FrontPage, type Item } from '../api'
import type { Words } from '../i18n/words'
import { withReads } from '../offline/reads'

/** For how long a page left open is not read again when it is seen again, in milliseconds. */
const FRESH = 10 * 60_000

/** A front page with its articles of the day, read each time it is come to; id is undefined elsewhere. */
export function useFront(id: string | undefined, words: Words) {
  const [page, setPage] = useState<FrontPage>()
  const [problem, setProblem] = useState('')
  const [busy, setBusy] = useState(false)
  // Only the last answer asked for counts.
  const turn = useRef(0)
  const at = useRef(0)

  const read = useCallback(
    async (ask: () => Promise<FrontPage>) => {
      const mine = ++turn.current
      setBusy(true)
      try {
        const p = await ask()
        if (turn.current !== mine) return
        at.current = Date.now()
        setPage({ ...p, picks: withReads(p.picks) })
        setProblem('')
      } catch (e) {
        if (turn.current === mine) setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
      } finally {
        if (turn.current === mine) setBusy(false)
      }
    },
    [words.offline],
  )
  const load = useCallback(async () => {
    if (id) await read(() => api.front(id))
  }, [id, read])
  useEffect(() => {
    // oxlint-disable-next-line react/set-state-in-effect
    void load()
    const back = () => {
      if (document.visibilityState === 'visible' && Date.now() - at.current > FRESH) void load()
    }
    document.addEventListener('visibilitychange', back)
    return () => document.removeEventListener('visibilitychange', back)
  }, [load])

  const shown = page && page.id === id ? page : undefined
  return {
    page: shown,
    items: shown?.picks ?? [],
    problem,
    busy,
    reload: load,
    more: () => read(() => api.moreOfFront(id!)),
    /** The same page with something changed in an article. */
    change: (set: (list: Item[]) => Item[]) => setPage((p) => p && { ...p, picks: set(p.picks) as FrontPage['picks'] }),
  }
}
