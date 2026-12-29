import type { Arranged, Source } from '../api'

// The person's own order of what they follow: folders, the sources in each, and last the sources in none, as the
// sidebar lists them. Every change is a whole new order, sent to the server in one go.

/** What is moved: a folder by its name, or a source by its id. */
export type Moved = { folder: string } | { source: string }

export function arrangedOf(sources: Source[]): Arranged[] {
  const folders = new Map<string, string[]>()
  for (const s of sources) folders.set(s.folder, [...(folders.get(s.folder) ?? []), s.id])
  const loose = folders.get('') ?? []
  folders.delete('')
  return [...[...folders].map(([folder, ids]) => ({ folder, sources: ids })), { folder: '', sources: loose }]
}

/** The sources in the order and the folders of an arrangement: what is shown before the server answers. */
export function inOrder(sources: Source[], to: Arranged[]): Source[] {
  return to.flatMap(({ folder, sources: ids }) =>
    ids.flatMap((id) => sources.filter((s) => s.id === id).map((s) => ({ ...s, folder }))),
  )
}

const without = (all: Arranged[], id: string) => all.map((f) => ({ ...f, sources: f.sources.filter((x) => x !== id) }))

function put<T>(list: T[], at: number, x: T): T[] {
  return [...list.slice(0, at), x, ...list.slice(at)]
}

/** Lets go of something on something else: it takes its place, going after it when it came from above. A source let go
 * on a folder goes at its end. Undefined when nothing changes. */
export function dropped(all: Arranged[], moved: Moved, on: Moved): Arranged[] | undefined {
  if ('folder' in moved) {
    const from = all.findIndex((f) => f.folder === moved.folder)
    const to =
      'folder' in on
        ? all.findIndex((f) => f.folder === on.folder)
        : all.findIndex((f) => f.sources.includes(on.source))
    // The sources in no folder stay last.
    const last = all.length - 2
    if (from < 0 || to < 0 || from === Math.min(to, last)) return
    return put(
      all.filter((_, i) => i !== from),
      Math.min(to, last),
      all[from],
    )
  }
  const id = moved.source
  const from = all.findIndex((f) => f.sources.includes(id))
  if (from < 0) return
  if ('folder' in on) {
    if (all[from].folder === on.folder) return
    return without(all, id).map((f) => (f.folder === on.folder ? { ...f, sources: [...f.sources, id] } : f))
  }
  if (on.source === id) return
  const to = all.findIndex((f) => f.sources.includes(on.source))
  if (to < 0) return
  const down = from === to && all[from].sources.indexOf(id) < all[to].sources.indexOf(on.source)
  return without(all, id).map((f, i) =>
    i === to ? { ...f, sources: put(f.sources, f.sources.indexOf(on.source) + (down ? 1 : 0), id) } : f,
  )
}

/** Moves something one step up (-1) or down (1): a folder among the folders, a source among those of its folder, and
 * past its first or last into the folder beside it. Undefined at the ends. */
export function stepped(all: Arranged[], moved: Moved, by: 1 | -1): Arranged[] | undefined {
  if ('folder' in moved) {
    const to = all[all.findIndex((f) => f.folder === moved.folder) + by]
    return to && to.folder !== '' ? dropped(all, moved, { folder: to.folder }) : undefined
  }
  const id = moved.source
  const from = all.findIndex((f) => f.sources.includes(id))
  if (from < 0) return
  const at = all[from].sources.indexOf(id)
  const beside = all[from].sources[at + by]
  if (beside) return dropped(all, moved, { source: beside })
  const next = all[from + by]
  if (!next) return
  return without(all, id).map((f, i) =>
    i === from + by ? { ...f, sources: by < 0 ? [...f.sources, id] : [id, ...f.sources] } : f,
  )
}
