import type { Pin } from '../api'
import type { Place } from './place'

/** What a place would be pinned as; nothing for Today, Everything and Later, which are always at hand, nor for what an
 * article is about. */
export function pinOf(p: Place): Pick<Pin, 'kind' | 'ref'> | undefined {
  if (p.watcher) return { kind: 'watcher', ref: p.watcher.id }
  if (p.source) return { kind: 'source', ref: p.source }
  if (p.label) return { kind: 'label', ref: p.label }
  if (p.folder) return { kind: 'folder', ref: p.folder }
}

export const samePin = (a: Pick<Pin, 'kind' | 'ref'>, b?: Pick<Pin, 'kind' | 'ref'>) =>
  a.kind === b?.kind && a.ref === b.ref

/** The pins with one more at the end, or without it. */
export function togglePin(pins: Pin[], pin: Pin): Pin[] {
  const rest = pins.filter((p) => !samePin(p, pin))
  return rest.length < pins.length ? rest : [...pins, pin]
}
