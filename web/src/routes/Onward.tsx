import { useState } from 'react'
import type { RoutePage } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'

/** Going on: one kept article at a time and one control, how far from here to look for it; or a thought. */
export function Onward({
  words,
  next,
  busy,
  aside,
  onAdd,
  onThink,
}: {
  words: Words
  /** Kept articles from the closest to the farthest, more of them near the start. */
  next: RoutePage['next']
  busy: boolean
  /** A stop is being changed: the card waits at the end of the route instead of following the page. */
  aside: boolean
  onAdd: (keptId: number) => void
  onThink: (text: string) => void
}) {
  const [far, setFar] = useState(0)
  const [thought, setThought] = useState<string>()
  const k = next[Math.min(far, next.length - 1)]
  return (
    <div
      className={`${aside ? 'relative' : 'sticky bottom-0'} z-sticky mt-auto bg-surface pt-1 pb-[calc(1rem+env(safe-area-inset-bottom))] lg:pb-6`}
    >
      <form
        aria-label={words.goOn}
        onSubmit={(e) => {
          e.preventDefault()
          if (busy) return
          if (thought === undefined) return k && onAdd(k.id)
          if (thought.trim()) onThink(thought.trim())
          setThought(undefined)
        }}
        style={{ borderColor: 'var(--hue-solid)' }}
        className="rounded-popover border-2 bg-surface p-4 shadow-3 lg:p-5"
      >
        {thought !== undefined ? (
          <>
            <textarea
              autoFocus
              value={thought}
              onChange={(e) => setThought(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Escape') setThought(undefined)
                if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) e.currentTarget.form?.requestSubmit()
              }}
              aria-label={words.thinkNow}
              placeholder={words.thinkNow}
              maxLength={4000}
              rows={2}
              className="field-sizing-content max-h-[40dvh] min-h-24 w-full resize-none bg-transparent font-serif text-[1.375rem] leading-[1.35] text-strong outline-none placeholder:text-muted"
            />
            <div className="mt-2 flex justify-end gap-2">
              <Button variant="ghost" className="max-lg:min-h-11" onClick={() => setThought(undefined)}>
                {words.cancel}
              </Button>
              <Button variant="primary" type="submit" disabled={!thought.trim()} className="max-lg:min-h-11">
                {words.add}
              </Button>
            </div>
          </>
        ) : (
          <>
            {k ? (
              <div
                aria-live="polite"
                className="flex h-[5.75rem] flex-col justify-start overflow-hidden"
                style={{ viewTransitionName: `k-${k.id}` }}
              >
                <p className="line-clamp-2 font-serif text-[1.25rem] leading-[1.3] text-strong lg:text-[1.375rem]">
                  {k.title}
                </p>
                <p className="mt-1.5 line-clamp-1 text-body lg:line-clamp-2 text-muted">{k.quote || k.source}</p>
              </div>
            ) : (
              <p className="pb-3 text-body text-muted">{words.nothingToAdd}</p>
            )}
            <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
              {next.length > 1 && (
                <label className="flex min-h-11 min-w-0 flex-1 basis-56 items-center gap-3 text-meta text-muted">
                  {words.near}
                  <input
                    type="range"
                    min={0}
                    max={next.length - 1}
                    value={Math.min(far, next.length - 1)}
                    onChange={(e) => setFar(Number(e.target.value))}
                    aria-label={words.howFar}
                    aria-valuetext={k?.title}
                    className="ui-range h-11 min-w-0 flex-1 cursor-grab touch-none active:cursor-grabbing"
                  />
                  {words.far}
                </label>
              )}
              <span className="ml-auto flex gap-2">
                <Button
                  variant="ghost"
                  className="ui-btn--icon max-lg:min-h-11 max-lg:min-w-11"
                  aria-label={words.writeThought}
                  title={words.writeThought}
                  onClick={() => setThought('')}
                >
                  <Icon name="pencil" />
                </Button>
                {k && (
                  <Button variant="primary" type="submit" className="max-lg:min-h-11">
                    <Icon name="plus" size="sm" />
                    {words.add}
                  </Button>
                )}
              </span>
            </div>
          </>
        )}
      </form>
    </div>
  )
}
