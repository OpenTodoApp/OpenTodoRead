import { useEffect, useState } from 'react'
import { api } from '../api'
import type { Words } from '../i18n/words'

/** How many texts of what was brought in from another app are still to be read from their pages; nothing when none is. */
export function TextsWaiting({ words }: { words: Words }) {
  const [waiting, setWaiting] = useState(0)
  useEffect(() => {
    const ask = () =>
      void api.importing().then(
        (r) => setWaiting(r.waiting),
        () => {}, // only a count: what is kept is there without it
      )
    ask()
    if (waiting === 0) return
    const t = setInterval(() => !document.hidden && ask(), 30_000)
    return () => clearInterval(t)
  }, [waiting])
  if (waiting === 0) return null
  return (
    <p role="status" className="text-meta text-muted">
      {words.textsWaiting(waiting)}
    </p>
  )
}
