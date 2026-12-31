import { useEffect, useState } from 'react'
import { api, type Kept } from '../api'

/** What a collection holds that is no article of a source: read again when away ends, as one of them may have been
 * changed or taken out meanwhile. */
export function usePagesIn(collection: string | undefined, away: boolean) {
  const [held, setHeld] = useState<{ of?: string; pages: Kept[]; next?: string }>({ pages: [] })
  const [turn, setTurn] = useState(0)
  useEffect(() => {
    if (!collection || away) return
    let gone = false
    api.memory({ category: collection, pages: true }).then(
      (r) => gone || setHeld({ of: collection, pages: r.kept, next: r.next }),
      () => gone || setHeld((h) => (h.of === collection ? h : { of: collection, pages: [] })), // the articles are there without them
    )
    return () => {
      gone = true
    }
  }, [collection, away, turn])
  const here = held.of === collection
  const { next } = held
  return {
    pages: here ? held.pages : [],
    /** Known for this collection. */
    known: !collection || here,
    reload: () => setTurn((n) => n + 1),
    more:
      collection && here && next
        ? () =>
            void api.memory({ category: collection, pages: true, before: next }).then(
              (r) => setHeld((h) => (h.of === collection ? { ...h, pages: [...h.pages, ...r.kept], next: r.next } : h)),
              () => {},
            )
        : undefined,
  }
}
