import type { Item } from '../api'

/** The other articles on the news of an article, which have no row of their own (OpenSpec: reading, "Each piece of news
 * once in a list"). */

/** How many sources other than its own wrote them. */
export function otherSources(item: Item): number {
  const all = new Set(item.versions?.map((v) => v.sourceId))
  all.delete(item.sourceId)
  return all.size
}

/** A list put together from more than one answer of the server, with each piece of news once: an article that is a
 * version of one before it is left out, unless the person did something with it. */
export function once(list: Item[]): Item[] {
  const told = new Set<number>()
  return list.filter((i) => {
    if (told.has(i.id) && !i.touched) return false
    for (const v of i.versions ?? []) told.add(v.id)
    return true
  })
}

/** Where an article is in a list: its row, or the row it is a version of. */
export function rowOf(list: Item[], id?: number | null): number {
  const own = list.findIndex((i) => i.id === id)
  return own >= 0 ? own : list.findIndex((i) => i.versions?.some((v) => v.id === id))
}

/** An article with one of its versions read or not; the same when that is none of its versions. */
export function withVersionRead(item: Item, id: number, read: boolean): Item {
  return item.versions?.some((v) => v.id === id)
    ? { ...item, versions: item.versions.map((v) => (v.id === id ? { ...v, read } : v)) }
    : item
}
