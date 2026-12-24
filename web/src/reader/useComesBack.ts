import { useEffect, useState } from 'react'
import { api, type Item, type Mark } from '../api'
import { isAsked } from '../memory/Asked'

/** What comes back by itself on Today: what was left before its end, read again each time the page is come back to, and
 * the highlights of the day, but for those to be asked first. The page is whole without either. */
export function useComesBack(shown: boolean) {
  const [halfway, setHalfway] = useState<Item[]>([])
  const [marks, setMarks] = useState<Mark[]>([])
  useEffect(() => {
    if (!shown) return
    api.halfway().then(
      (r) => setHalfway(r.items ?? []),
      () => {},
    )
    api.givenBack(10).then(
      (r) => setMarks((r.marks ?? []).filter((m) => !isAsked(m))),
      () => {},
    )
  }, [shown])
  return { halfway, setHalfway, marks }
}
