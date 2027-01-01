import { memo, useState, type KeyboardEvent, type Ref } from 'react'
import type { TableCard } from '../api'
import type { Words } from '../i18n/words'
import { small } from '../podcasts/Cover'

/** What a card shows, the same on the table, in the column of a phone and beside the text. Far away, only its name. */
export const CardFace = memo(function CardFace({
  card: c,
  words,
  far = false,
  writing = false,
  onWords,
  onWritten,
}: {
  card: TableCard
  words: Words
  far?: boolean
  /** Its words are being written. */
  writing?: boolean
  onWords?: (words: string) => void
  onWritten?: () => void
}) {
  const w = words.tables
  const [missing, setMissing] = useState(false)
  if (c.kind === 'heading')
    return (
      <div className="font-serif text-[2rem] leading-[2.75rem] tracking-[-0.015em] text-strong">
        {writing ? (
          <Growing value={c.words} label={w.heading} line onChange={onWords} onDone={onWritten} />
        ) : (
          <p className="min-w-24 break-words whitespace-pre-wrap">
            {c.words || <span className="text-faint">{w.heading}</span>}
          </p>
        )}
      </div>
    )
  if (c.kind === 'note')
    return (
      <div
        data-hue={c.hue}
        className={`note-hue min-h-19 rounded-card border px-3.5 py-3 ${far ? 'h-full overflow-hidden' : ''} text-[0.90625rem] leading-[1.375rem] text-default shadow-2 ${c.hue ? 'border-transparent bg-hue-soft' : 'border-default bg-surface'}`}
      >
        {writing ? (
          <Growing value={c.words} label={w.note} onChange={onWords} onDone={onWritten} />
        ) : (
          <p className={`break-words whitespace-pre-wrap ${far ? 'line-clamp-2 text-[1.5rem] leading-8' : ''}`}>
            {c.words}
          </p>
        )}
      </div>
    )
  if (c.kind === 'quote')
    return (
      <div
        className={`rounded-card border border-default bg-surface px-4 py-3.5 shadow-2 ${far ? 'h-full overflow-hidden' : ''}`}
      >
        <blockquote
          className={`font-serif text-strong ${far ? 'line-clamp-2 text-[1.5rem] leading-8' : 'line-clamp-9 text-prose'}`}
        >
          <span className="marker-line">{c.words}</span>
        </blockquote>{' '}
        {!far && c.note && <p className="mt-2 line-clamp-3 text-meta text-default">{c.note}</p>}{' '}
        {!far && <p className="mt-2 truncate text-hint text-muted">{c.title || c.source}</p>}
      </div>
    )
  return (
    <div className={`overflow-hidden rounded-card border border-default bg-surface shadow-2 ${far ? 'h-full' : ''}`}>
      {!far && c.picture && !missing && (
        <img
          src={small(c.picture)}
          alt=""
          draggable={false}
          loading="lazy"
          decoding="async"
          onError={() => setMissing(true)}
          className="h-31 w-full bg-sunken object-cover"
        />
      )}
      <div className="px-3.5 py-3">
        {!far && <p className="mb-1 truncate text-hint text-muted">{c.source}</p>}{' '}
        <p
          className={`font-serif break-words text-strong ${far ? `text-[1.5rem] leading-8 ${c.picture && !missing ? 'line-clamp-5' : 'line-clamp-2'}` : 'line-clamp-4 text-[1.0625rem] leading-[1.4375rem]'}`}
        >
          {c.title}
        </p>
      </div>
    </div>
  )
})

/** A field as tall as what is written in it. */
export function Growing({
  value,
  label,
  placeholder,
  line = false,
  auto = true,
  fieldRef,
  className = '',
  onChange,
  onDone,
  onKeyDown,
  onFocus,
  onSelect,
}: {
  value: string
  label: string
  placeholder?: string
  /** One line only: Enter ends it. */
  line?: boolean
  /** It takes the keyboard when it appears. */
  auto?: boolean
  fieldRef?: Ref<HTMLTextAreaElement>
  className?: string
  onChange?: (value: string) => void
  onDone?: () => void
  onKeyDown?: (e: KeyboardEvent<HTMLTextAreaElement>) => void
  onFocus?: () => void
  onSelect?: (at: number) => void
}) {
  return (
    <div className={`grid *:col-start-1 *:row-start-1 *:break-words *:whitespace-pre-wrap ${className}`}>
      <span aria-hidden="true" className="invisible min-h-[1lh]">
        {(value || placeholder) + ' '}
      </span>
      <textarea
        ref={fieldRef}
        autoFocus={auto}
        rows={1}
        value={value}
        aria-label={label}
        placeholder={placeholder}
        maxLength={4000}
        onFocus={(e) => {
          if (auto) e.target.setSelectionRange(value.length, value.length)
          onFocus?.()
        }}
        onChange={(e) => onChange?.(line ? e.target.value.replace(/\s*\n\s*/g, ' ') : e.target.value)}
        onSelect={(e) => onSelect?.(e.currentTarget.selectionStart)}
        onBlur={onDone}
        onKeyDown={(e) => {
          if (e.nativeEvent.isComposing) return
          if (onDone && (e.key === 'Escape' || (e.key === 'Enter' && (line || e.metaKey || e.ctrlKey)))) {
            e.preventDefault()
            e.stopPropagation()
            e.currentTarget.blur()
          }
          onKeyDown?.(e)
        }}
        className="w-full min-w-0 resize-none overflow-hidden bg-transparent text-inherit outline-none select-text placeholder:text-faint"
      />
    </div>
  )
}
