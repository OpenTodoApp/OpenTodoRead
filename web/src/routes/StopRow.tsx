import { useEffect, useRef } from 'react'
import type { Bond, Route, Step } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import { hueOfRoute } from './line'
import { useWords } from './useWords'

const bonds: Bond[] = ['supports', 'deepens', 'contradicts']

/** Where the line passes on each side, from the left of the stops. */
export const laneX = (right: boolean) => (right ? 36 : 12)

/** A stop of a route: a kept article with one small line, its highlight or why it is there, or a thought. Its dot is the handle: up
 * and down moves it, across the line makes it contradict. Opened, everything about it can be changed in place. */
export function StopRow({
  words,
  item,
  step: s,
  place,
  right,
  open,
  held,
  crossings,
  onOpen,
  onChange,
  onRemove,
  onCross,
  onRead,
  onKey,
  onDrag,
  onDrop,
}: {
  words: Words
  item: string
  step: Step
  place: number
  right: boolean
  open: boolean
  held: boolean
  /** The other routes the article is in. */
  crossings: Route[]
  onOpen: (on: boolean) => void
  onChange: (c: { bond?: Bond | ''; text?: string }) => void
  onRemove: () => void
  onCross: (route: number) => void
  onRead: () => void
  onKey: (key: string) => void
  /** The pointer, while the stop is dragged. */
  onDrag: (x: number, y: number) => void
  onDrop: () => void
}) {
  const k = s.kept
  // Opened, why is in its field, so that saving it moves nothing under the pointer.
  const why = open ? '' : s.text
  const row = useRef<HTMLLIElement>(null)
  const from = useRef<{ x: number; y: number }>(undefined)
  const moved = useRef(false)
  // A stop carried past the edge of the page takes the page along.
  useEffect(() => {
    if (held) row.current?.scrollIntoView?.({ block: 'nearest' })
  }, [held, place])
  const drop = () => {
    if (!from.current) return
    from.current = undefined
    if (moved.current) onDrop()
  }
  return (
    <li
      ref={row}
      data-item={item}
      data-right={right}
      style={{ viewTransitionName: k ? `k-${k.id}` : `t-${s.id}` }}
      className={`relative scroll-mt-16 scroll-mb-16 pl-16 ${held ? 'z-raised' : ''}`}
    >
      <button
        type="button"
        aria-label={words.moveStop(k?.title ?? s.text)}
        style={{ left: laneX(right) - 22, transition: 'left 250ms ease-out' }}
        className="absolute top-0 z-raised flex size-11 cursor-grab touch-none items-center justify-center rounded-full active:cursor-grabbing"
        onPointerDown={(e) => {
          from.current = { x: e.clientX, y: e.clientY }
          moved.current = false
          e.currentTarget.setPointerCapture(e.pointerId)
        }}
        onPointerMove={(e) => {
          if (!from.current) return
          if (Math.hypot(e.clientX - from.current.x, e.clientY - from.current.y) > 6) moved.current = true
          if (moved.current) onDrag(e.clientX, e.clientY)
        }}
        onPointerUp={drop}
        onPointerCancel={drop}
        onClick={() => !moved.current && onOpen(!open)}
        onKeyDown={(e) => {
          if (!e.key.startsWith('Arrow')) return
          e.preventDefault()
          onKey(e.key)
        }}
      >
        <span
          style={{ borderColor: 'var(--hue-solid)' }}
          className={`rounded-full border-4 transition hover:scale-125 ${k ? 'size-5 bg-surface' : 'size-4 bg-hue-solid'} ${held ? 'scale-150' : ''}`}
        />
      </button>
      <div
        className={`rounded-popover transition ${held || open ? '-mx-2 bg-pop px-2 shadow-2' : ''} ${open ? 'mb-3 pb-4' : ''}`}
      >
        {!k && open ? (
          <Text words={words} step={s} onSave={(text) => onChange({ text })} onDone={() => onOpen(false)} />
        ) : (
          <button
            type="button"
            onClick={() => onOpen(!open)}
            aria-expanded={open}
            className="block min-h-11 w-full cursor-pointer py-2.5 text-left"
          >
            {k ? (
              <>
                <span className="flex items-baseline gap-2">
                  <span className="min-w-0 text-title text-strong">{k.title}</span>
                  {s.addedBy === 'ai' && <ByAi words={words} />}
                </span>
                {(why || k.quote) && (
                  <span
                    className={`mt-0.5 text-body ${why ? 'block text-hue italic' : `text-muted ${open ? 'block' : 'line-clamp-1'}`}`}
                  >
                    {why || k.quote}
                  </span>
                )}
              </>
            ) : (
              <span className="block font-serif text-[1.0625rem] leading-[1.45] text-hue italic">
                {s.text} {s.addedBy === 'ai' && <ByAi words={words} />}
              </span>
            )}
          </button>
        )}
        {open && (
          <div className="route-rise flex flex-col gap-3">
            {k && (
              <div role="group" aria-label={words.bearing} className="flex flex-wrap gap-2">
                {bonds.map((b) => (
                  <button
                    key={b}
                    type="button"
                    aria-pressed={s.bond === b}
                    onClick={() => onChange({ bond: s.bond === b ? '' : b })}
                    className={`min-h-9 cursor-pointer rounded-full border px-3 text-meta font-medium max-lg:min-h-11 ${
                      s.bond === b
                        ? 'border-transparent bg-hue-soft text-hue'
                        : 'border-default text-default hover:bg-hover'
                    }`}
                  >
                    {words[b]}
                  </button>
                ))}
              </div>
            )}
            {k && <Text words={words} step={s} onSave={(text) => onChange({ text })} onDone={() => onOpen(false)} />}
            {crossings.map((r) => (
              <button
                key={r.id}
                type="button"
                data-hue={hueOfRoute(r.id)}
                onClick={() => onCross(r.id)}
                className="flex min-h-9 cursor-pointer items-center gap-3 text-left text-body text-strong hover:underline max-lg:min-h-11"
              >
                <span aria-hidden="true" className="h-1.5 w-6 shrink-0 rounded-full bg-hue-solid" />
                {r.title}
              </button>
            ))}
            <div className="-mr-2 flex items-center">
              <span className="min-w-0 flex-1 truncate text-meta text-muted">{k?.source}</span>
              {k && (
                <Button variant="ghost" size="sm" className="max-lg:min-h-11" onClick={onRead}>
                  {words.readKept}
                </Button>
              )}
              <Button variant="ghost" size="sm" className="max-lg:min-h-11" onClick={onRemove}>
                {words.takeOut}
              </Button>
            </div>
          </div>
        )}
      </div>
    </li>
  )
}

function ByAi({ words }: { words: Words }) {
  return (
    <span role="img" aria-label={words.addedByAi} data-tip={words.addedByAi} className="shrink-0 text-muted not-italic">
      <Icon name="sparkles" size="xs" />
    </span>
  )
}

/** Why an article is there, in a field; or the words of a thought, as they look. */
function Text({
  words,
  step: s,
  onSave,
  onDone,
}: {
  words: Words
  step: Step
  onSave: (text: string) => void
  onDone: () => void
}) {
  const { text, setText, save } = useWords(s.text, onSave, !s.kept)
  const label = s.kept ? words.whyHint : words.thought
  return (
    <textarea
      value={text}
      onChange={(e) => setText(e.target.value)}
      onBlur={save}
      onKeyDown={(e) => {
        if (e.key !== 'Enter' || e.shiftKey) return
        e.preventDefault()
        save()
        onDone()
      }}
      aria-label={label}
      placeholder={label}
      maxLength={4000}
      rows={1}
      className={`field-sizing-content resize-none ${
        s.kept
          ? 'ui-input h-auto max-lg:min-h-11'
          : 'block w-full bg-transparent py-2.5 font-serif text-[1.0625rem] leading-[1.45] text-hue italic outline-none'
      }`}
    />
  )
}
