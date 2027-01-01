import type { api, Item, State } from '../api'
import { isIn } from './collections'
import { isEpisode } from './episodes'
import { putOff } from './place'
import type { Bulk } from './SelectionBar'

/** Where an article is, in one word. An old copy on the device does not say it: it is worked out as far as it can be. */
export const stateOf = (i: Item): State => i.state ?? (i.read ? 'read' : i.later ? 'later' : 'new')

/** Whether it still waits for the person: not read, not put off, and not opened. What Read offers by itself is only this. */
export const waits = (i: Item) => !i.read && !putOff(i) && stateOf(i) !== 'started'

/** Where a person moves an article to. */
export type Move = Exclude<State, 'started'>

/** What moving an article changes in it, as the server will say it. until is when what is put off comes back. */
export function moved(to: State, until = 'someday'): Partial<Item> {
  switch (to) {
    case 'new':
      return {
        state: to,
        read: false,
        readAt: undefined,
        later: undefined,
        place: undefined,
        left: undefined,
        position: undefined,
      }
    case 'later':
      return { state: to, read: false, readAt: undefined, later: until }
    case 'started':
      return { state: to, read: false, readAt: undefined }
    default:
      return { state: to, read: true, readAt: new Date().toISOString() }
  }
}

/** What tells the server that an article is where it was again. */
export function backTo(was: Item): Parameters<typeof api.setItem>[1] {
  const state = stateOf(was)
  const { later = '', place, position } = was
  return { ...(state !== 'later' && { state }), later, place, position }
}

/** What a change took the place of in an article, with what it did not have: undoing leaves nothing of the change. */
export const asIt = (was: Item, change: Partial<Item>): Partial<Item> =>
  Object.fromEntries(Object.keys(change).map((k) => [k, was[k as keyof Item]]))

/** What a change of many does to one of them, as the server will say it. kept are the ids of the copies made, by article. */
export function changedBy(bulk: Bulk, i: Item, kept?: Record<number, number>): Partial<Item> {
  switch (bulk.do) {
    case 'skip':
      return i.read ? {} : moved(stateOf(i) === 'started' ? 'read' : 'skipped')
    case 'keep':
      return kept?.[i.id] ? { kept: kept[i.id] } : {}
    case 'later':
      return moved('later', bulk.until)
    case 'label':
      return { labels: [...new Set([...i.labels, bulk.label])] }
    case 'unlabel':
      return { labels: i.labels.filter((l) => !isIn(l, bulk.label)) }
    default:
      return { ...moved(bulk.do), ...(isEpisode(i) && { position: undefined }) }
  }
}
