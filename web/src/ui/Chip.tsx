import type { ReactNode } from 'react'

export type Hue =
  'red' | 'orange' | 'yellow' | 'lime' | 'green' | 'teal' | 'cyan' | 'blue' | 'indigo' | 'violet' | 'pink' | 'slate'

/** Every hue, in the order of the rainbow, for choosing one. */
export const HUES: Hue[] = [
  'red',
  'orange',
  'yellow',
  'lime',
  'green',
  'teal',
  'cyan',
  'blue',
  'indigo',
  'violet',
  'pink',
  'slate',
]

/** A label or a name on a soft tint, in the metadata size, as OpenTodo's label chips. `temporary` draws a dashed outline
 * instead of the tint: something that may go, such as a collection the AI made. */
export function Chip({
  hue = 'slate',
  temporary = false,
  title,
  children,
}: {
  hue?: Hue
  temporary?: boolean
  title?: string
  children: ReactNode
}) {
  return (
    <span
      data-hue={hue}
      data-tip={title}
      className={`inline-flex items-center gap-1 rounded-chip text-hint text-hue ${temporary ? 'border border-dashed border-current/50 px-[5px]' : 'bg-hue-soft px-1.5 py-px'}`}
    >
      {children}
    </span>
  )
}

const hues: Hue[] = ['teal', 'blue', 'violet', 'orange', 'green', 'pink', 'cyan', 'indigo', 'lime', 'red', 'yellow']

/** The same name always gets the same hue. */
export function hueOf(name: string): Hue {
  let h = 0
  for (const c of name) h = (h * 31 + c.charCodeAt(0)) >>> 0
  return hues[h % hues.length]
}
