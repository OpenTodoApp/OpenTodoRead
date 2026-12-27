import { useEffect, useState } from 'react'
import { api, type Item } from '../api'

/** What was left before its end, read again each time Today is come back to. The page is whole without it. */
export function useHalfway(shown: boolean) {
  const [halfway, setHalfway] = useState<Item[]>([])
  useEffect(() => {
    if (!shown) return
    api.halfway().then(
      (r) => setHalfway(r.items ?? []),
      () => {},
    )
  }, [shown])
  return [halfway, setHalfway] as const
}
