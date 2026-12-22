import { useEffect, useState } from 'react'
import type { RoutePage, Step } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import { glide } from './glide'
import { laneX } from './StopRow'

type StepKept = NonNullable<Step['kept']>

/** Where a route goes on, on its own line: what the person makes of the last articles, once there are two to put
 * together, and a few kept articles that could come next, each a stop not taken yet. */
export function Next({
  words,
  steps,
  next,
  right,
  busy,
  onAdd,
  onThink,
  onFind,
}: {
  words: Words
  steps: Step[]
  /** Kept articles from the closest to the farthest, more of them near the start. */
  next: RoutePage['next']
  /** On which side of the line the route ends. */
  right: boolean
  busy: boolean
  onAdd: (keptId: number) => void
  onThink: (text: string) => void
  /** Kept articles about some words, that are not in the route. */
  onFind: (q: string) => Promise<StepKept[]>
}) {
  const few = steps.length ? 3 : 5
  const [from, setFrom] = useState(0)
  const [q, setQ] = useState('')
  const [found, setFound] = useState<StepKept[]>()
  const [thought, setThought] = useState('')
  const said = q.trim()
  useEffect(() => {
    if (!said) return
    let on = true
    const t = setTimeout(() => void onFind(said).then((l) => on && setFound(l)), 250)
    return () => {
      on = false
      clearTimeout(t)
    }
    // The search is asked again when the words change, not when the page draws again.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [said])
  const start = from < next.length ? from : 0
  const shown = said ? (found ?? []).slice(0, 5) : next.slice(start, start + few)
  const more = next.length > few
  const x = laneX(right)
  const ready = steps.slice(-2).length === 2 && steps.slice(-2).every((s) => s.kept)

  return (
    <section aria-label={words.goOn} className="relative pb-6">
      {ready && (
        <form
          data-item="thought"
          className="relative mb-2 pl-16"
          onSubmit={(e) => {
            e.preventDefault()
            if (thought.trim() && !busy) onThink(thought.trim())
          }}
        >
          <Dot x={x} thought />
          <textarea
            value={thought}
            onChange={(e) => setThought(e.target.value)}
            onKeyDown={(e) => {
              if (e.key !== 'Enter' || e.shiftKey) return
              e.preventDefault()
              e.currentTarget.form?.requestSubmit()
            }}
            aria-label={words.whatTheyTell}
            placeholder={words.whatTheyTell}
            maxLength={4000}
            rows={1}
            className="field-sizing-content block min-h-11 w-full resize-none bg-transparent py-1.5 font-serif text-[1.375rem] leading-[1.35] text-hue italic outline-none placeholder:text-muted"
          />
          {thought.trim() && (
            <Button variant="primary" size="sm" type="submit" className="route-rise mt-1 mb-2 max-lg:min-h-11">
              {words.add}
            </Button>
          )}
        </form>
      )}
      {next.length === 0 && steps.length === 0 ? (
        <p className="text-body text-muted">{words.nothingToAdd}</p>
      ) : (
        next.length > 0 && (
          <>
            <h2 className="flex min-h-11 items-center pl-16 text-meta text-muted">
              {steps.length ? words.comesNext : words.startFrom}
            </h2>
            <ul data-item="ways" className="relative">
              {shown.map((k) => (
                <li key={k.id} className="relative pl-16" style={{ viewTransitionName: `k-${k.id}` }}>
                  <Dot x={x} />
                  <button
                    type="button"
                    disabled={busy}
                    onClick={() => {
                      onAdd(k.id)
                      setQ('')
                      setFrom(0)
                    }}
                    className="group -mx-2 flex w-[calc(100%+1rem)] min-h-11 cursor-pointer items-center gap-3 rounded-control px-2 py-2 text-left hover:bg-hover"
                  >
                    <span className="min-w-0 flex-1">
                      <span className="block text-title text-default group-hover:text-strong">
                        <span className="sr-only">{words.add}: </span>
                        {k.title}
                      </span>
                      <span className="mt-0.5 line-clamp-1 text-body text-muted">{k.quote || k.source}</span>
                    </span>
                    <Icon name="plus" className="shrink-0 text-accent" />
                  </button>
                </li>
              ))}
              {said && found && found.length === 0 && (
                <li className="flex min-h-11 items-center pl-16 text-body text-muted">{words.noKeptFound}</li>
              )}
            </ul>
            {more && (
              <div className="mt-2 flex flex-wrap items-center gap-2 pl-16">
                <label className="flex min-h-9 min-w-0 flex-1 basis-40 items-center gap-2 rounded-control bg-sunken px-3 max-lg:min-h-11">
                  <Icon name="search" size="sm" className="shrink-0 text-muted" />
                  <input
                    type="search"
                    value={q}
                    onChange={(e) => setQ(e.target.value)}
                    aria-label={words.searchMemory}
                    placeholder={words.searchKept}
                    maxLength={200}
                    className="min-w-0 flex-1 bg-transparent text-body text-default outline-none placeholder:text-muted"
                  />
                </label>
                {!said && (
                  <Button
                    variant="ghost"
                    size="sm"
                    className="max-lg:min-h-11"
                    onClick={() => glide(() => setFrom(start + few))}
                  >
                    {words.showOthers}
                  </Button>
                )}
              </div>
            )}
          </>
        )
      )}
    </section>
  )
}

/** A stop not taken yet: a dashed ring for an article, a faint dot for a thought. */
function Dot({ x, thought = false }: { x: number; thought?: boolean }) {
  return (
    <span
      aria-hidden="true"
      style={{ left: x - (thought ? 8 : 10), borderColor: 'var(--hue-solid)' }}
      className={`absolute bg-surface ${thought ? 'top-3.5 size-4 border-2' : 'top-3 size-5 border-2 border-dashed'} rounded-full`}
    />
  )
}
