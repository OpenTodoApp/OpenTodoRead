import { useEffect, useState } from 'react'
import { api, type Starter } from '../api'
import type { Words } from '../i18n/words'
import { Button } from '../ui'

/** The subjects that have a selection of sources to start from. When they cannot be had, nothing is said of them. */
export function Starters({
  words,
  seen,
  onPick,
}: {
  words: Words
  /** As already known (the workbench). */
  seen?: Starter[]
  onPick: (s: Starter) => void
}) {
  const [subjects, setSubjects] = useState(seen ?? [])
  useEffect(() => {
    if (seen) return
    api.starters(document.documentElement.lang || 'en').then(
      (r) => setSubjects(r.subjects),
      () => {},
    )
  }, [seen])
  if (subjects.length === 0) return null
  return (
    <section aria-label={words.several.subjects} className="flex flex-col gap-3">
      <h3 className="text-meta font-medium text-muted">{words.several.subjects}</h3>
      <ul className="flex flex-wrap gap-2">
        {subjects.map((s) => (
          <li key={s.id}>
            <Button size="sm" className="rounded-full max-lg:min-h-11" onClick={() => onPick(s)}>
              {s.name}
            </Button>
          </li>
        ))}
      </ul>
    </section>
  )
}
