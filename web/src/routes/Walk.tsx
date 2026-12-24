import { useMemo, useRef, useState } from 'react'
import type { RoutePage } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import { useModal } from '../ui/useModal'
import { counts, hueOfRoute } from './line'

/** Walking a route: one stop at a time, full screen. Of a long one, first
 * only what counts: the thoughts, what turned it, and what the person explained. */
export function Walk({
  words,
  page: { route, steps },
  onRead,
  onClose,
}: {
  words: Words
  page: RoutePage
  onRead: (keptId: number) => void
  onClose: () => void
}) {
  const [all, setAll] = useState(false)
  const short = useMemo(() => (steps.length <= 12 ? steps : steps.filter((s, i) => counts(s) || i === 0)), [steps])
  const stops = all ? steps : short
  const [i, setI] = useState(0)
  const dialog = useModal()
  const touch = useRef<number>(undefined)
  const s = stops[i]
  const to = (n: number) => setI(Math.max(0, Math.min(stops.length - 1, n)))
  const lead = i === 0 ? '' : !s.kept ? words.routeLead.thought : words.routeLead[s.bond || 'then']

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
        <div key={s.id} className="route-rise mx-auto my-auto flex w-full max-w-[52rem] flex-col px-5 py-6 lg:px-10">
          {lead && <p className="font-serif text-[1.125rem] text-hue italic lg:text-[1.25rem]">{lead}</p>}
          <p className="mt-2 font-serif text-[1.5rem] leading-[1.25] tracking-[-0.01em] text-balance lg:text-[2.25rem]">
            {s.kept ? s.kept.title : s.text}
          </p>
          {s.kept?.quote && <p className="mt-3 max-w-[36rem] text-prose text-default">{s.kept.quote}</p>}
          {s.kept && (
            <button
              type="button"
              onClick={() => onRead(s.kept!.id)}
              data-tip={words.readKept}
              className="mt-4 flex min-h-11 cursor-pointer items-center gap-2 self-start text-left text-prose text-default hover:underline"
            >
              {s.kept.source || words.readKept}
              <Icon name="arrow-right" size="sm" className="shrink-0" />
            </button>
          )}
          {s.kept && s.text && (
            <p className="mt-4 max-w-[36rem] font-serif text-[1.0625rem] text-hue italic">{s.text}</p>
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
            max={stops.length - 1}
            value={i}
            onChange={(e) => to(Number(e.target.value))}
            aria-label={words.stop}
            aria-valuetext={s.kept?.title ?? s.text}
            className="ui-range h-11 min-w-0 flex-1 cursor-pointer"
          />
          <Button
            variant="ghost"
            className="ui-btn--icon -mr-3 min-h-11 min-w-11 text-hue"
            aria-label={i === stops.length - 1 ? words.finishWalk : words.stopAfter}
            data-focus
            onClick={() => (i === stops.length - 1 ? onClose() : to(i + 1))}
          >
            <Icon name={i === stops.length - 1 ? 'check' : 'arrow-right'} />
          </Button>
        </div>
        {short.length < steps.length && (
          <Button
            variant="link"
            className="min-h-11 text-hue"
            onClick={() => {
              const other = all ? short : steps
              setAll(!all)
              // The same stop; one that is not in the short walk starts it again.
              setI(Math.max(0, other.indexOf(s)))
            }}
          >
            {all ? words.onlyWhatCounts(short.length) : words.allStops(steps.length)}
          </Button>
        )}
      </div>
    </dialog>
  )
}
