import { useMemo, useRef, useState } from 'react'
import type { RoutePage } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import { useModal } from '../ui/useModal'
import { counts, hueOfRoute } from './line'

/** Walking a route: one stop at a time, full screen, and at the end what the person thinks now. Of a long one, first
 * only what counts: the thoughts, what turned it, and what the person explained. */
export function Walk({
  words,
  page: { route, steps },
  onThink,
  onRead,
  onClose,
}: {
  words: Words
  page: RoutePage
  onThink: (text: string) => void
  onRead: (keptId: number) => void
  onClose: () => void
}) {
  const [all, setAll] = useState(false)
  const short = useMemo(() => (steps.length <= 12 ? steps : steps.filter((s, i) => counts(s) || i === 0)), [steps])
  const stops = all ? steps : short
  const [i, setI] = useState(0)
  const [text, setText] = useState('')
  const dialog = useModal()
  const touch = useRef<number>(undefined)
  const s = stops[i]
  const to = (n: number) => setI(Math.max(0, Math.min(stops.length, n)))
  const lead = i === 0 || !s ? '' : !s.kept ? words.routeLead.thought : words.routeLead[s.bond || 'then']

  return (
    <dialog
      ref={dialog}
      aria-label={route.title}
      data-hue={hueOfRoute(route.id)}
      onClose={onClose}
      onKeyDown={(e) => {
        if (['TEXTAREA', 'INPUT'].includes((e.target as HTMLElement).tagName)) return
        if (e.key === 'ArrowRight') to(i + 1)
        if (e.key === 'ArrowLeft') to(i - 1)
      }}
      onTouchStart={(e) => {
        touch.current = (e.target as HTMLElement).tagName === 'INPUT' ? undefined : e.touches[0].clientX
      }}
      onTouchEnd={(e) => {
        if (touch.current === undefined) return
        const d = e.changedTouches[0].clientX - touch.current
        if (Math.abs(d) > 50) to(i + (d < 0 ? 1 : -1))
      }}
      className="fixed inset-0 m-0 h-dvh max-h-none w-screen max-w-none flex-col bg-hue-soft text-strong outline-none open:flex"
    >
      <div className="flex items-center justify-between gap-3 px-5 pt-[calc(1rem+env(safe-area-inset-top))] lg:px-10 lg:pt-8">
        <p className="truncate text-body font-medium text-hue">{route.title}</p>
        <Button
          variant="ghost"
          className="ui-btn--icon min-h-11 min-w-11 shrink-0 text-hue"
          aria-label={words.close}
          onClick={onClose}
        >
          <Icon name="x" />
        </Button>
      </div>
      <div className="flex min-h-0 flex-1 flex-col overflow-y-auto" aria-live="polite">
        <div
          key={s?.id ?? 'end'}
          className="route-rise mx-auto my-auto flex w-full max-w-[52rem] flex-col px-5 py-6 lg:px-10"
        >
          {s ? (
            <>
              {lead && <p className="font-serif text-[1.5rem] text-hue italic lg:text-[2rem]">{lead}</p>}
              <p className="mt-2 font-serif text-[1.875rem] leading-[1.2] tracking-[-0.01em] text-balance lg:text-[3.25rem] lg:leading-[1.12]">
                {s.kept ? s.kept.quote || s.kept.title : s.text}
              </p>
              {s.kept && (
                <button
                  type="button"
                  onClick={() => onRead(s.kept!.id)}
                  aria-label={`${words.readKept}: ${s.kept.title}`}
                  className="mt-4 flex min-h-11 cursor-pointer items-center gap-2 self-start text-left text-prose text-default hover:underline"
                >
                  {s.kept.quote ? s.kept.title : s.kept.source}
                  <Icon name="arrow-right" size="sm" className="shrink-0" />
                </button>
              )}
              {s.kept && s.text && (
                <p className="mt-4 max-w-[36rem] font-serif text-[1.25rem] text-hue italic">{s.text}</p>
              )}
            </>
          ) : (
            <form
              onSubmit={(e) => {
                e.preventDefault()
                if (text.trim()) onThink(text.trim())
                onClose()
              }}
            >
              <textarea
                autoFocus
                value={text}
                onChange={(e) => setText(e.target.value)}
                aria-label={words.endOfRoute}
                placeholder={words.endOfRoute}
                maxLength={4000}
                rows={1}
                className="field-sizing-content w-full resize-none bg-transparent font-serif text-[1.875rem] leading-[1.2] outline-none placeholder:text-muted lg:text-[3.25rem]"
              />
              <Button variant="primary" size="lg" type="submit" className="mt-6">
                {text.trim() ? words.addToRoute : words.finishWalk}
              </Button>
            </form>
          )}
        </div>
      </div>
      <div className="mx-auto w-full max-w-[52rem] px-5 pb-[calc(1.25rem+env(safe-area-inset-bottom))] lg:px-10 lg:pb-10">
        <div className="flex items-center gap-2">
          <Button
            variant="ghost"
            className="ui-btn--icon -ml-3 min-h-11 min-w-11 text-hue"
            aria-label={words.stopBefore}
            disabled={i === 0}
            onClick={() => to(i - 1)}
          >
            <Icon name="arrow-left" />
          </Button>
          <input
            type="range"
            min={0}
            max={stops.length}
            value={i}
            onChange={(e) => to(Number(e.target.value))}
            aria-label={words.stop}
            aria-valuetext={s ? (s.kept?.title ?? s.text) : words.endOfRoute}
            className="ui-range h-11 min-w-0 flex-1 cursor-pointer"
          />
          <Button
            variant="ghost"
            className="ui-btn--icon -mr-3 min-h-11 min-w-11 text-hue"
            aria-label={words.stopAfter}
            data-focus
            disabled={i === stops.length}
            onClick={() => to(i + 1)}
          >
            <Icon name="arrow-right" />
          </Button>
        </div>
        {short.length < steps.length && (
          <Button
            variant="link"
            className="min-h-11 text-hue"
            onClick={() => {
              const other = all ? short : steps
              setAll(!all)
              // The same stop, or the end; one that is not in the short walk starts it again.
              setI(s ? Math.max(0, other.indexOf(s)) : other.length)
            }}
          >
            {all ? words.onlyWhatCounts(short.length) : words.allStops(steps.length)}
          </Button>
        )}
      </div>
    </dialog>
  )
}
