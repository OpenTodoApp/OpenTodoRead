import { useState } from 'react'

type Held = { of: string; ids: ReadonlySet<number>; last?: number }
const none: ReadonlySet<number> = new Set()

/** The articles chosen in a list, to decide on all of them at once. `of` names the list: going to another one ends it.
 * What is chosen may be more than what is on the screen, when a whole list or a whole source was. */
export function useSelection(of: string) {
  const [held, setHeld] = useState<Held>()
  if (held && held.of !== of) setHeld(undefined)
  const now = held?.of === of ? held : undefined
  return {
    on: !!now,
    ids: now?.ids ?? none,
    /** Begins choosing, with an article or with none. */
    start: (id?: number) => setHeld({ of, ids: new Set(id === undefined ? [] : [id]), last: id }),
    /** Chooses an article or lets it go; with range, all those between it and the last one pressed, in their order. */
    press: (id: number, order: number[], range = false) =>
      setHeld((h) => {
        if (!h) return h
        const [from, to] = [order.indexOf(h.last ?? -1), order.indexOf(id)]
        const ids = new Set(h.ids)
        if (range && from >= 0 && to >= 0)
          order.slice(Math.min(from, to), Math.max(from, to) + 1).forEach((i) => ids.add(i))
        else if (!ids.delete(id)) ids.add(id)
        return { ...h, ids, last: id }
      }),
    /** Chooses these too. */
    add: (more: number[]) => setHeld((h) => h && { ...h, ids: new Set([...h.ids, ...more]) }),
    end: () => setHeld(undefined),
  }
}

export type Selection = ReturnType<typeof useSelection>
