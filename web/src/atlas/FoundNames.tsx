import { useEffect, useState } from 'react'
import { api, type EntityCount } from '../api'
import type { Words } from '../i18n/words'
import { Icon } from '../ui'
import { KindDot } from './NameMap'

const MOST = 4

/** The names that begin as what is searched, over what a search finds: the page of one has more than a list of articles. */
export function FoundNames({ q, words, onOpen }: { q: string; words: Words; onOpen: (e: EntityCount) => void }) {
  const [found, setFound] = useState<{ q: string; names: EntityCount[] }>()
  useEffect(() => {
    // What is asked with a field or a quote is for the articles.
    if (q.length < 2 || q.length > 60 || /[:"]/.test(q)) return
    let current = true
    api.atlas({ q }).then(
      (a) => current && setFound({ q, names: a.names.filter((n) => n.count > 1).slice(0, MOST) }),
      () => {}, // the search itself says that the server is away
    )
    return () => void (current = false)
  }, [q])
  if (!found || found.q !== q || found.names.length === 0) return null
  return (
    <ul aria-label={words.atlas.names} className="mt-3">
      {found.names.map((n) => (
        <li key={n.id}>
          <button
            type="button"
            onClick={() => onOpen(n)}
            className="-mx-2 flex min-h-10 w-[calc(100%+1rem)] cursor-pointer items-center gap-2.5 rounded-control px-2 text-start hover:bg-hover pointer-coarse:min-h-11"
          >
            <KindDot kind={n.kind} />
            <span className="min-w-0 truncate font-serif text-[1.0625rem] text-strong">{n.name}</span>
            <Icon name="chevron-right" className="text-muted" />
          </button>
        </li>
      ))}
    </ul>
  )
}
