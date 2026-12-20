import type { Entity, Show } from '../api'
import type { Words } from '../i18n/words'

/** What the list shows: every source, a folder, one source, a label or who an article is about; unread, saved or all;
 * and the words searched. */
export type Place = { show: Show; source?: string; folder?: string; label?: string; entity?: Entity; q?: string }

/** A list's time: the hour today, the day before that. */
export function when(iso: string, lang: string, now = Date.now()): string {
  const d = new Date(iso)
  const hours = (now - d.getTime()) / 3_600_000
  if (hours < 24) return d.toLocaleTimeString(lang, { hour: '2-digit', minute: '2-digit' })
  return d.toLocaleDateString(lang, { day: 'numeric', month: 'short' })
}

/** The day, written out: "Sunday 20 December". */
export function day(lang: string, now = Date.now()): string {
  return new Date(now).toLocaleDateString(lang, { weekday: 'long', day: 'numeric', month: 'long' })
}

/** Whether the place is one of the three plain views (to read, all, saved), with no source, folder, label or entity. */
export function plain(p: Place): boolean {
  return !p.source && !p.folder && !p.label && !p.entity
}

/** When an article put off comes back: tonight (until five in the afternoon), tomorrow morning, at the weekend, or
 * when there is time. Times are the person's own, sent as RFC 3339. */
export function laterChoices(words: Words, now = new Date()): { label: string; until: string }[] {
  const at = (days: number, hour: number) => {
    const d = new Date(now)
    d.setDate(d.getDate() + days)
    d.setHours(hour, 0, 0, 0)
    return d.toISOString()
  }
  const toSaturday = (6 - now.getDay() + 7) % 7 || 7
  return [
    ...(now.getHours() < 17 ? [{ label: words.tonight, until: at(0, 19) }] : []),
    { label: words.tomorrow, until: at(1, 8) },
    ...(toSaturday > 1 ? [{ label: words.weekend, until: at(toSaturday, 9) }] : []),
    { label: words.someday, until: 'someday' },
  ]
}
