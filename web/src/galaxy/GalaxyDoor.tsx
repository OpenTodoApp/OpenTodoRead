import type { Words } from '../i18n/words'
import { Icon } from '../ui'
import type { StarHue } from './sky'

/** A few groups of stars, always the same: where each is, how wide, and how many. */
const groups: [hue: StarHue, x: number, y: number, wide: number, stars: number][] = [
  ['blue', 168, 20, 15, 20],
  ['teal', 206, 48, 14, 18],
  ['orange', 236, 17, 13, 17],
  ['pink', 268, 45, 14, 18],
  ['violet', 300, 18, 13, 16],
  ['yellow', 331, 46, 12, 14],
]

const stars = (() => {
  let seed = 11
  const rnd = () => (seed = (seed * 16807) % 2147483647) / 2147483647
  const bell = () => rnd() + rnd() + rnd() - 1.5
  return groups.flatMap(([hue, x, y, wide, n]) =>
    Array.from({ length: n }, () => ({
      hue,
      x: +(x + bell() * wide * 1.6).toFixed(1),
      y: +(y + bell() * wide).toFixed(1),
      r: +(0.7 + rnd() ** 3 * 1.9).toFixed(1),
    })),
  )
})()

/** The galaxy's door in the library of a phone, whose bar has no place for it: a strip of sky with its name. On a computer
 * the sidebar has it. */
export function GalaxyDoor({ words, onOpen }: { words: Words; onOpen: () => void }) {
  return (
    <button
      type="button"
      onClick={onOpen}
      className="relative flex min-h-16 w-full cursor-pointer items-center gap-2.5 overflow-hidden rounded-card bg-sunken px-4 text-start active:bg-hover lg:hidden"
    >
      <svg
        aria-hidden="true"
        viewBox="0 0 350 64"
        preserveAspectRatio="xMaxYMid slice"
        className="absolute inset-0 size-full"
      >
        <defs>
          <filter id="door-mist" x="-50%" y="-50%" width="200%" height="200%">
            <feGaussianBlur stdDeviation="9" />
          </filter>
        </defs>
        {groups.map(([hue, x, y, wide]) => (
          <circle
            key={hue}
            data-hue={hue}
            cx={x}
            cy={y}
            r={wide}
            opacity={0.22}
            filter="url(#door-mist)"
            className="fill-hue-solid"
          />
        ))}
        {stars.map((s, i) => (
          <circle key={i} data-hue={s.hue} cx={s.x} cy={s.y} r={s.r} className="fill-hue-solid" />
        ))}
      </svg>
      <Icon name="orbit" className="relative text-muted" />
      <span className="relative text-body font-medium text-strong">{words.galaxy.title}</span>
    </button>
  )
}
