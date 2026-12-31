import type { Entity, Item, Order, ListShow, Watcher } from '../api'
import type { Words } from '../i18n/words'

/** What the list shows: every source, a folder, one source, a label, who an article is about or what a watcher found;
 * unread, all or, of a source or a folder, read; and the month it begins with. */
export type Place = {
  show: ListShow
  source?: string
  folder?: string
  label?: string
  entity?: Entity
  watcher?: Watcher
  month?: string
  /** Its order, when the person turned it; a source and a folder remember theirs on the server. */
  order?: Order
}

/** A list's time: the hour today, the day before that, with its year when it is another one. */
export function when(iso: string, lang: string, now = Date.now()): string {
  const d = new Date(iso)
  const hours = (now - d.getTime()) / 3_600_000
  if (hours < 24) return d.toLocaleTimeString(lang, { hour: '2-digit', minute: '2-digit' })
  return shortDay(d, lang, now)
}

/** A day in a list: "Dec 2", and "Dec 2, 2025" when it is not of this year. */
export function shortDay(d: Date, lang: string, now = Date.now()): string {
  const year = d.getFullYear() === new Date(now).getFullYear() ? undefined : 'numeric'
  return d.toLocaleDateString(lang, { day: 'numeric', month: 'short', year })
}

/** The day, written out: "Sunday 20 December". */
export function day(lang: string, now = Date.now()): string {
  return new Date(now).toLocaleDateString(lang, { weekday: 'long', day: 'numeric', month: 'long' })
}

/** Whether the place is one of the two plain views (to read, all), with no source, folder, label, entity or
 * watcher. */
export function plain(p: Place): boolean {
  return !p.source && !p.folder && !p.label && !p.entity && !p.watcher
}

/** Whether the place is Today's: what is to read, the five first. It has an order of its own. */
export function isToday(p: Place): boolean {
  return plain(p) && p.show === 'unread' && !p.month
}

/** Whether an article is put off right now: until the person has time, or until a moment still to come. One whose time
 * has come is among the unread again. */
export function putOff(i: Pick<Item, 'later'>, now = Date.now()): boolean {
  return !!i.later && (i.later === 'someday' || Date.parse(i.later) > now)
}

/** When an article put off comes back: tonight (until five in the afternoon), tomorrow morning, at the weekend, or
 * when there is time, each with the time it names; first, for one put off already, now. Times are the person's own, sent as RFC 3339. */
export function laterChoices(
  words: Words,
  lang: string,
  now = new Date(),
  off = false,
): { label: string; hint: string; until: string }[] {
  const at = (days: number, hour: number) => {
    const d = new Date(now)
    d.setDate(d.getDate() + days)
    d.setHours(hour, 0, 0, 0)
    return d
  }
  const hour = (d: Date) => d.toLocaleTimeString(lang, { hour: '2-digit', minute: '2-digit' })
  const toSaturday = (6 - now.getDay() + 7) % 7 || 7
  const tonight = at(0, 19)
  const tomorrow = at(1, 8)
  const saturday = at(toSaturday, 9)
  return [
    ...(off ? [{ label: words.laterNow, hint: '', until: '' }] : []),
    ...(now.getHours() < 17 ? [{ label: words.tonight, hint: hour(tonight), until: tonight.toISOString() }] : []),
    { label: words.tomorrow, hint: hour(tomorrow), until: tomorrow.toISOString() },
    ...(toSaturday > 1
      ? [
          {
            label: words.weekend,
            hint: saturday.toLocaleString(lang, { weekday: 'short', hour: '2-digit', minute: '2-digit' }),
            until: saturday.toISOString(),
          },
        ]
      : []),
    { label: words.someday, hint: '', until: 'someday' },
  ]
}
