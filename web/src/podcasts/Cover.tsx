import { useState } from 'react'
import { hueOf } from '../ui'

/** The small copy the server makes of a cover, which podcasts give in up to 3000 by 3000 pixels. */
export const small = (picture: string) => (picture.startsWith('/api/v1/image?') ? `${picture}&w=640` : picture)

type Of = { name: string; picture?: string }

/** The cover of a podcast or an episode, square; its initial on its own colour when it has none, or it does not come.
 * Decorative: its name is beside it. */
export function Cover({ of, eager = false, className = '' }: { of: Of; eager?: boolean; className?: string }) {
  const [missing, setMissing] = useState('')
  const box = `block aspect-square shrink-0 overflow-hidden ${className}`
  if (of.picture && of.picture !== missing)
    return (
      <img
        src={small(of.picture)}
        alt=""
        draggable={false}
        decoding="async"
        loading={eager ? 'eager' : 'lazy'}
        onError={() => setMissing(of.picture!)}
        className={`bg-sunken object-cover ${box}`}
      />
    )
  return (
    <span aria-hidden="true" data-hue={hueOf(of.name)} className={`@container ${box}`}>
      <span className="grid size-full place-items-center bg-hue-soft font-serif text-[46cqw] leading-none text-hue">
        {[...of.name.trim()][0]?.toUpperCase()}
      </span>
    </span>
  )
}

/** The colours of a cover behind the top of its page, fading into it. */
export function Glow({ of, className = '' }: { of: Of; className?: string }) {
  const [missing, setMissing] = useState('')
  const look = 'size-full scale-125 opacity-35 blur-[72px] saturate-150 dark:opacity-40'
  return (
    <div
      aria-hidden="true"
      className={`pointer-events-none absolute inset-x-0 top-0 h-[36rem] overflow-hidden mask-b-from-20% forced-colors:hidden ${className}`}
    >
      {of.picture && of.picture !== missing ? (
        <img
          src={small(of.picture)}
          alt=""
          onError={() => setMissing(of.picture!)}
          className={`object-cover ${look}`}
        />
      ) : (
        <span data-hue={hueOf(of.name)} className={`block bg-hue-solid ${look}`} />
      )}
    </div>
  )
}
