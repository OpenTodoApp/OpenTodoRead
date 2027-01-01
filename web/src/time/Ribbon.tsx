import type { Piece } from '../api'
import { takes } from './choose'

/** What one goes through, as a line: a piece for each, as long as it takes, full as far as it was read or heard. What is
 * heard has a colour of its own. Before beginning it is all full, with the room that is left. */
export function Ribbon({
  pieces,
  done,
  minutes = 0,
  label,
  className = 'h-2 gap-1',
}: {
  pieces: Piece[]
  done?: number[]
  /** The time there is, when more than what they take is to be seen. */
  minutes?: number
  /** What it says; without, it is decorative. */
  label?: string
  className?: string
}) {
  const spare = Math.max(0, minutes - takes(pieces))
  return (
    <div
      {...(label ? { role: 'img', 'aria-label': label } : { 'aria-hidden': true })}
      className={`flex text-strong ${className}`}
    >
      {pieces.map((p, i) => (
        <span
          key={p.item.id}
          data-hue="violet"
          className={`h-full min-w-1 basis-0 overflow-hidden rounded-full transition-[flex-grow] duration-(--duration-emphasis) ease-calm motion-reduce:transition-none ${p.as === 'listen' ? 'bg-hue-solid/30' : 'bg-accent/30'}`}
          style={{ flexGrow: p.minutes }}
        >
          <span
            className={`block h-full rounded-full transition-[width] duration-(--duration-ui) ease-calm motion-reduce:transition-none ${p.as === 'listen' ? 'bg-hue-solid' : 'bg-accent'}`}
            style={{ width: `${(done ? done[i] : 1) * 100}%` }}
          />
        </span>
      ))}
      {spare > 0 && <span className="h-full basis-0 rounded-full bg-current/15" style={{ flexGrow: spare }} />}
    </div>
  )
}
