import type { ReactNode } from 'react'

export type Hue =
  'red' | 'orange' | 'yellow' | 'lime' | 'green' | 'teal' | 'cyan' | 'blue' | 'indigo' | 'violet' | 'pink' | 'slate'

/** A label or a name on a soft tint, in the metadata size, as OpenTodo's label chips. */
export function Chip({ hue = 'slate', children }: { hue?: Hue; children: ReactNode }) {
  return (
    <span
      data-hue={hue}
      className="inline-flex items-center gap-1 rounded-chip bg-hue-soft px-1.5 py-px text-hint text-hue"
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
