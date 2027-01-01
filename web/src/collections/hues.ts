import { useSyncExternalStore } from 'react'
import type { LabelCount } from '../api'
import { hueOf, type Hue } from '../ui'

// The colours the person gave their collections, by name: every place a collection is named shows them.
let chosen: Record<string, Hue> = {}
const listeners = new Set<() => void>()

/** Says what colours the collections have now. */
export function setCollectionHues(labels: Pick<LabelCount, 'label' | 'hue'>[]) {
  chosen = Object.fromEntries(labels.flatMap((l) => (l.hue ? [[l.label, l.hue]] : [])))
  for (const l of listeners) l()
}

const subscribe = (l: () => void) => {
  listeners.add(l)
  return () => void listeners.delete(l)
}

/** The colour of a collection: its own, or that of the nearest one it is in which has its own, or the one that goes with
 * the name of the first of them. So what is in a collection looks like it. */
export function hueIn(own: Record<string, Hue>, name: string): Hue {
  let at = name
  while (!Object.hasOwn(own, at)) {
    const up = at.lastIndexOf('/')
    if (up < 0) return hueOf(at)
    at = at.slice(0, up)
  }
  return own[at]
}

/** What says the colour of a collection, here. */
export function useCollectionHue() {
  const own = useSyncExternalStore(subscribe, () => chosen)
  return (name: string) => hueIn(own, name)
}
