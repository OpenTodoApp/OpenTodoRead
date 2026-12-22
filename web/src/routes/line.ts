import type { Route, Step } from '../api'
import type { Hue } from '../ui'

// How a route is drawn: a line that crosses over where an article contradicts it, and folds between thoughts when long.

const hues: Hue[] = ['orange', 'violet', 'blue', 'teal', 'pink', 'lime', 'indigo', 'red', 'cyan', 'yellow', 'green']

/** The colour of a route, its own whatever it is called; routes opened one after the other differ. */
export const hueOfRoute = (id: number): Hue => hues[id % hues.length]

/** On which side of the line each stop is: an article that contradicts crosses over. */
export function lanes(contradicts: boolean[]): boolean[] {
  let right = false
  return contradicts.map((c) => (c ? (right = !right) : right))
}

/** The height of a line in the list, and how far a side is from its middle. */
export const LINE = 64
const LANE = 9

/** The line of a route in the list, in the room there is: its stops are closer together the more there are. */
export function trace(line: NonNullable<Route['line']>, room: number) {
  const step = Math.min(56, Math.max(0, room - 24) / Math.max(1, line.length - 1))
  const side = lanes(line.map((s) => !!s.contradicts))
  // A line that never turns is in the middle, beside its title.
  const lane = side.includes(!side[0]) ? LANE : 0
  const at = side.map((right, i) => ({ x: 12 + i * step, y: LINE / 2 + (right ? lane : -lane) }))
  let d = at.length ? `M${at[0].x} ${at[0].y}` : ''
  for (let i = 1; i < at.length; i++) {
    const [p, q] = [at[i - 1], at[i]]
    const mid = (p.x + q.x) / 2
    d += p.y === q.y ? ` H${q.x}` : ` C${mid} ${p.y} ${mid} ${q.y} ${q.x} ${q.y}`
  }
  return { at, d, step }
}

/** What counts in a long route: the thoughts, what turned the line, and what the person explained. */
export const counts = (s: Step) => !s.kept || s.bond === 'contradicts' || s.text !== ''

/** Stops drawn as one: a stop on its own, or a run of them folded. first is the place of the first in the route. */
export type Item = { key: string; steps: Step[]; folded: boolean; first: number }

/** What of a route is on the page: all of a short one; of a long one what counts, the last three stops, and what was
 * unfolded or moved, by key. A run of the others folds. */
export function fold(steps: Step[], unfolded: Set<string>): Item[] {
  const one = (s: Step, first: number): Item => ({ key: `s${s.id}`, steps: [s], folded: false, first })
  if (steps.length <= 8) return steps.map(one)
  const items: Item[] = []
  let run: Step[] = []
  const flush = (next: number) => {
    if (!run.length) return
    const key = `f${run[0].id}`
    const first = next - run.length
    if (run.length < 3 || unfolded.has(key)) items.push(...run.map((s, i) => one(s, first + i)))
    else items.push({ key, steps: run, folded: true, first })
    run = []
  }
  steps.forEach((s, i) => {
    if (!counts(s) && i < steps.length - 3 && !unfolded.has(`s${s.id}`)) return void run.push(s)
    flush(i)
    items.push(one(s, i))
  })
  return items
}
