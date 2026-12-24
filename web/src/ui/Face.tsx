import { useState } from 'react'
import type { Cover, Drawn, FaceOf } from '../api'

export const COVERS: Cover[] = ['sun', 'arches', 'tiles', 'peaks', 'moon']

/** What a person who never chose has. */
export const FIRST_FACE: Drawn = { kind: 'initials', hue: 'teal' }

/** The first letters of the first two words of a name or an address, as OpenTodo's avatars. */
export function initials(name: string): string {
  const [a, b] = name.split(/[\s@._-]+/).filter(Boolean)
  return `${[...(a ?? '·')][0]}${b ? [...b][0] : ''}`.toUpperCase()
}

const SIZES = { sm: 'size-6 text-hint', lg: 'size-14 text-h3', xl: 'size-24 text-display' }

/** A person, round: their initials or a cover in one hue, or their photo. Decorative, beside their name. A photo that
 * cannot be shown leaves the initials. */
export function Face({
  of,
  size = 'sm',
}: {
  of: { name: string; email: string; face?: FaceOf }
  size?: keyof typeof SIZES
}) {
  const face = of.face ?? FIRST_FACE
  const src = face.kind === 'photo' ? `/api/v1/me/picture?v=${face.version}` : undefined
  const [failed, setFailed] = useState<string>()
  return (
    <span
      aria-hidden="true"
      data-hue={face.kind === 'photo' ? FIRST_FACE.hue : face.hue}
      className={`relative grid shrink-0 place-items-center overflow-hidden rounded-full bg-hue-soft font-semibold text-hue ${SIZES[size]}`}
    >
      {face.kind === 'initials' || face.kind === 'photo' ? (
        initials(of.name || of.email)
      ) : (
        <Drawing cover={face.kind} />
      )}
      {src && failed !== src && (
        <img
          src={src}
          alt=""
          draggable={false}
          className="absolute inset-0 size-full object-cover"
          onError={() => setFailed(src)}
        />
      )}
    </span>
  )
}

const solid = { fill: 'var(--hue-solid)' }

/** Five drawings, like the covers of a series of books, in the hue around them. */
function Drawing({ cover }: { cover: Cover }) {
  return (
    <svg viewBox="0 0 48 48" className="size-full" {...solid}>
      {cover === 'sun' && (
        <>
          <circle cx="24" cy="21" r="9" />
          <path d="M0 32 Q12 24 24 32 T48 32 V48 H0Z" opacity="0.4" />
          <path d="M0 39 Q12 32 24 39 T48 39 V48 H0Z" />
        </>
      )}
      {cover === 'arches' &&
        [37, 27, 17, 7].map((r, i) => <circle key={r} cx="24" cy="48" r={r} opacity={0.25 + i * 0.25} />)}
      {cover === 'tiles' && (
        <>
          <path d="M0 0 H24 A24 24 0 0 1 0 24Z M24 24 H48 A24 24 0 0 1 24 48Z" />
          <path d="M48 0 V24 A24 24 0 0 1 24 0Z M0 48 V24 A24 24 0 0 1 24 48Z" opacity="0.4" />
        </>
      )}
      {cover === 'peaks' && (
        <>
          <path d="M-2 48 L17 17 L34 48Z" opacity="0.4" />
          <path d="M16 48 L32 24 L50 48Z" />
          <circle cx="34" cy="13" r="4.5" />
        </>
      )}
      {cover === 'moon' && (
        <>
          <circle cx="24" cy="24" r="16" />
          <circle cx="31" cy="19" r="14" fill="var(--hue-soft)" />
          <circle cx="33" cy="20" r="2.5" />
        </>
      )}
    </svg>
  )
}
