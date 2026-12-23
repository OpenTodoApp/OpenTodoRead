import type { CSSProperties, ReactNode } from 'react'
import type { Words } from '../i18n/words'
import { clock } from '../reader/episodes'
import { Icon } from '../ui'
import { speeds, type State, type Voice } from './player'

// The pieces the bar under the page and the episode's own page share.

export function Key({
  label,
  className = '',
  onClick,
  children,
}: {
  label: string
  className?: string
  onClick: () => void
  children: ReactNode
}) {
  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      onClick={onClick}
      className={`grid h-9 min-w-9 shrink-0 cursor-pointer place-items-center rounded-full px-1.5 text-meta text-default tabular-nums hover:bg-hover max-lg:h-11 max-lg:min-w-11 ${className}`}
    >
      {children}
    </button>
  )
}

export function PlayKey({
  words,
  state,
  big = false,
  onPlay,
  onPause,
}: {
  words: Words
  state: State
  big?: boolean
  onPlay: () => void
  onPause: () => void
}) {
  const on = state === 'playing' || state === 'loading'
  return (
    <button
      type="button"
      aria-label={on ? words.pause : words.listen}
      title={on ? words.pause : words.listen}
      onClick={on ? onPause : onPlay}
      className={`grid shrink-0 cursor-pointer place-items-center rounded-full bg-accent text-on-accent hover:bg-accent-hover ${big ? 'size-14' : 'size-9 max-lg:size-11'}`}
    >
      <Icon
        name={on ? 'pause' : 'play'}
        size={big ? 'lg' : 'sm'}
        className={`fill-current ${state === 'loading' ? 'animate-pulse motion-reduce:animate-none' : ''}`}
      />
    </button>
  )
}

/** The speed, a choice of the browser's own so a phone opens its wheel. */
export function Speed({ words, speed, onSpeed }: { words: Words; speed: number; onSpeed: (speed: number) => void }) {
  const lang = document.documentElement.lang || 'en'
  return (
    <select
      aria-label={words.speed}
      title={words.speed}
      value={speed}
      onChange={(e) => onSpeed(Number(e.target.value))}
      className="h-9 w-14 shrink-0 cursor-pointer appearance-none rounded-full bg-transparent text-center text-meta text-default tabular-nums [text-align-last:center] hover:bg-hover max-lg:h-11"
    >
      {speeds.map((s) => (
        <option key={s} value={s} className="bg-pop">
          {s.toLocaleString(lang)}×
        </option>
      ))}
    </select>
  )
}

/** The voice that says an article, among those the device has for its language. */
export function Voices({ words, voice, onVoice }: { words: Words; voice: Voice; onVoice: (uri: string) => void }) {
  if (voice.all.length < 2) return null
  return (
    <span className="relative -ms-3 flex max-w-[calc(100%+1.25rem)] min-w-0 items-center justify-self-start">
      <select
        aria-label={words.voice}
        title={words.voice}
        value={voice.uri}
        onChange={(e) => onVoice(e.target.value)}
        className="field-sizing-content h-9 max-w-full min-w-0 cursor-pointer appearance-none truncate rounded-full bg-transparent ps-3 pe-5 text-meta text-default hover:bg-hover max-lg:h-11"
      >
        {voice.all.map((v) => (
          <option key={v.uri} value={v.uri} className="bg-pop">
            {v.name}
          </option>
        ))}
      </select>
      <Icon name="chevron-right" size="xs" className="pointer-events-none absolute end-1 rotate-90 text-muted" />
    </span>
  )
}

/** Where the episode is, to drag. Until its length is known there is nowhere to go. */
export function Line({
  words,
  at,
  length,
  className = '',
  onSeek,
}: {
  words: Words
  at: number
  length: number
  className?: string
  onSeek: (at: number) => void
}) {
  return (
    <input
      type="range"
      min={0}
      max={Math.max(1, Math.floor(length))}
      value={length ? Math.floor(at) : 0}
      disabled={!length}
      aria-label={words.placeInEpisode}
      aria-valuetext={length ? words.atOf(clock(at), clock(length)) : undefined}
      style={{ '--fill': length ? `${Math.min(100, (at / length) * 100)}%` : '0%' } as CSSProperties}
      onChange={(e) => onSeek(Number(e.target.value))}
      className={`ui-range h-5 min-w-0 cursor-pointer disabled:cursor-default ${className}`}
    />
  )
}

/** What is left, as players write it: −22:50. */
export const left = (at: number, length: number) => (length ? `−${clock(length - at)}` : '')
