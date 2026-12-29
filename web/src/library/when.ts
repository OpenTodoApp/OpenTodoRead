import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { isEpisode } from '../reader/episodes'
import { stateOf } from '../reader/state'

/** How many days ago a moment was, by the person's calendar. */
export function daysAgo(iso: string, now = Date.now()): number {
  const day = (t: number) => {
    const d = new Date(t)
    return Date.UTC(d.getFullYear(), d.getMonth(), d.getDate()) / 86_400_000
  }
  return Math.max(0, day(now) - day(Date.parse(iso)))
}

const near = (lang: string, ago: number) => new Intl.RelativeTimeFormat(lang, { numeric: 'auto' }).format(-ago, 'day')

const year = (iso: string, now: number) =>
  new Date(iso).getFullYear() === new Date(now).getFullYear() ? undefined : ('numeric' as const)

/** The day over the articles of a day: "Today", "Yesterday", "Wednesday 23 December". */
export function dayName(iso: string, lang: string, now = Date.now()): string {
  const ago = daysAgo(iso, now)
  const name =
    ago < 2
      ? near(lang, ago)
      : new Date(iso).toLocaleDateString(lang, {
          weekday: 'long',
          day: 'numeric',
          month: 'long',
          year: year(iso, now),
        })
  return name[0].toLocaleUpperCase(lang) + name.slice(1)
}

/** The heading over the rows of a list by date: the day for a week, then the month. */
export function periodName(iso: string, lang: string, now = Date.now()): string {
  const ago = daysAgo(iso, now)
  if (ago < 2) return dayName(iso, lang, now)
  const name = new Date(iso).toLocaleDateString(
    lang,
    ago < 7 ? { weekday: 'long' } : { month: 'long', year: year(iso, now) },
  )
  return name[0].toLocaleUpperCase(lang) + name.slice(1)
}

/** The day after a word: "today", "yesterday", "on Wednesday", "on Dec 12". */
export function since(iso: string, words: Words, lang: string, now = Date.now()): string {
  const ago = daysAgo(iso, now)
  if (ago < 2) return near(lang, ago)
  const d = new Date(iso)
  return ago < 7
    ? words.library.onDay(d.toLocaleDateString(lang, { weekday: 'long' }))
    : words.library.onDate(d.toLocaleDateString(lang, { day: 'numeric', month: 'short', year: year(iso, now) }))
}

/** Where an article is, in words, with the day it was read or skipped unless the day stands over it. */
export function whereIs(item: Item, words: Words, lang: string, now?: number, dated = true): string {
  const w = words.library
  const state = stateOf(item)
  if (isEpisode(item) && state === 'read') return words.heard
  if (isEpisode(item) && state === 'later') return words.putOffEpisodes
  if (state !== 'read' && state !== 'skipped') return w[state]
  return w[state](dated && item.readAt ? since(item.readAt, words, lang, now) : '')
}
