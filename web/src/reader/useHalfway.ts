import { useEffect, useState } from 'react'
import { api, type Item } from '../api'
import { isEpisode } from './episodes'

/** What was left before its end, read again each time Today is come back to. The page is whole without it.
 * Episodes wait in the podcasts' own place. */
export function useHalfway(shown: boolean) {
  const [halfway, setHalfway] = useState<Item[]>([])
  useEffect(() => {
    if (!shown) return
    api.halfway().then(
      (r) => setHalfway((r.items ?? []).filter((i) => !isEpisode(i))),
      () => {},
    )
  }, [shown])
  return [halfway, setHalfway] as const
}
