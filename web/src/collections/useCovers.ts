import { useEffect, useState } from 'react'
import { api, type LabelCount, type LabelCover } from '../api'

/** The covers of the collections, read when their page is come to and when they change; without them the page has the
 * names all the same. */
export function useCovers(shown: boolean, labels: LabelCount[]) {
  const [covers, setCovers] = useState<Record<string, LabelCover>>({})
  const names = labels.map((l) => l.label).join('\n')
  useEffect(() => {
    if (!shown) return
    let gone = false
    api.labels(true).then(
      (r) =>
        gone || setCovers(Object.fromEntries(r.labels.flatMap((l) => (l.cover ? [[l.label, l.cover] as const] : [])))),
      () => {},
    )
    return () => {
      gone = true
    }
  }, [shown, names])
  return covers
}
