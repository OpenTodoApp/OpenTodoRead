import type { Piece } from '../api'

// Changing what fits in the time a person has, without asking the server again: it gave others with its answer.

/** The times one can have, as the slider goes through them: fine where a minute counts. */
export const TIMES = [5, 10, 15, 20, 25, 30, 40, 50, 60, 75, 90, 120]

export const takes = (pieces: Piece[]) => pieces.reduce((n, p) => n + p.minutes, 0)

/** What is read comes before what is heard, and a part of something after what is whole. */
const inOrder = (pieces: Piece[]) =>
  pieces.toSorted((a, b) => Number(a.as === 'listen') - Number(b.as === 'listen') || Number(!!a.of) - Number(!!b.of))

/** Puts another in place of a piece: the first that fits in its time and in what was left over, and fills a good half of
 * it; else any that fits, or a part of something long. Nothing when there is none. */
export function another(pieces: Piece[], others: Piece[], at: number, minutes: number) {
  const old = pieces[at]
  const rest = pieces.toSpliced(at, 1)
  const room = minutes - takes(rest)
  const least = Math.min(5, Math.ceil(minutes / 2))
  const known = new Set(rest.map((p) => p.item.sourceId))
  const like = others.filter((p) => p.as === old.as && (p.why !== 'new' || !known.has(p.item.sourceId)))
  const whole = like.filter((p) => p.minutes <= room)
  const part = room >= least && !rest.some((p) => p.of) ? like.find((p) => p.long && p.minutes > room) : undefined
  const one =
    whole.find((p) => p.minutes * 2 >= room) ?? (part && { ...part, minutes: room, of: part.minutes }) ?? whole[0]
  if (!one) return undefined
  return {
    pieces: inOrder(rest.toSpliced(at, 0, one)),
    others: [
      ...others.filter((p) => p.item.id !== one.item.id),
      { ...old, minutes: old.of ?? old.minutes, of: undefined },
    ],
  }
}
