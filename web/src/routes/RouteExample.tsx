import type { Words } from '../i18n/words'
import { lanes } from './line'
import { laneX } from './StopRow'

/** What a route is, for who has none: a line of words, and a small one drawn as a real one is. Each stop draws the line
 * down to the next, so that it holds however tall the words are. */
export function RouteExample({ words }: { words: Words }) {
  const { title, stops } = words.routeExample
  const at = lanes(stops.map((s) => s.bond === 'contradicts')).map(laneX)
  return (
    <section className="mt-8 max-w-[40rem]">
      <p className="text-prose leading-relaxed text-default">{words.whatRoutesAre}</p>
      <figure data-hue="blue" className="mt-10">
        <figcaption>
          <span className="text-meta text-muted">{words.forExample}</span>
          <span className="mt-1 block font-serif text-[1.5rem] leading-tight text-strong">{title}</span>
        </figcaption>
        <ol className="mt-6">
          {stops.map((s, i) => (
            <li key={s.text} className="relative pb-5 pl-16">
              {i < stops.length - 1 && (
                <svg
                  aria-hidden="true"
                  viewBox="0 0 48 100"
                  preserveAspectRatio="none"
                  className="absolute top-3 left-0 h-full w-12 overflow-visible"
                  fill="none"
                  stroke="var(--hue-solid)"
                  strokeWidth={6}
                >
                  <path
                    vectorEffect="non-scaling-stroke"
                    d={`M${at[i]} 0 C${at[i]} 50 ${at[i + 1]} 50 ${at[i + 1]} 100`}
                  />
                </svg>
              )}
              <span
                aria-hidden="true"
                style={{ left: at[i], borderColor: 'var(--hue-solid)' }}
                className={`absolute top-3 z-raised -translate-1/2 rounded-full border-4 ${s.bond ? 'size-5 bg-surface' : 'size-4 bg-hue-solid'}`}
              />
              <span
                className={
                  s.bond
                    ? 'block text-title text-strong'
                    : 'block font-serif text-[1.25rem] leading-snug text-hue italic'
                }
              >
                {s.text}
              </span>
              <span className={`block text-meta ${s.bond === 'contradicts' ? 'font-medium text-hue' : 'text-muted'}`}>
                {s.bond ? words[s.bond] : words.yourThought}
              </span>
            </li>
          ))}
        </ol>
      </figure>
    </section>
  )
}
