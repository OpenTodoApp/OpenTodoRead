import { useState } from 'react'

/** How the person arranged the columns on this device (they are about its screen, so they are not on the server). */
export interface Columns {
  /** The sidebar's width in rem; the usual one when absent. */
  sidebar?: number
  /** The sidebar is a strip of icons. */
  strip?: boolean
  /** The article's width in rem; the usual one when absent. */
  article?: number
  /** One column at a time, as at first: the list as wide as the window, and an open article in its place, as on a phone.
   * Off, the two are side by side. */
  one?: boolean
}

/** Widths in rem. The list has no width of its own: it takes what is left, and never less than `list`. The styles in
 * Reader hold the columns to these in a window that became narrower, without forgetting what was chosen. */
export const width = { sidebar: { min: 13, usual: 15, max: 22.5 }, article: { min: 22, usual: 40 }, list: 22 }

const key = 'otr.columns'

function read(): Columns {
  try {
    const c = JSON.parse(localStorage.getItem(key) ?? '{}') as Record<string, unknown> | null
    const rem = (v: unknown) => (typeof v === 'number' && v > 0 ? v : undefined)
    return { sidebar: rem(c?.sidebar), article: rem(c?.article), strip: c?.strip === true, one: c?.one !== false }
  } catch {
    return { one: true }
  }
}

export function useColumns(): [Columns, (change: Partial<Columns>) => void] {
  const [columns, setColumns] = useState(read)
  function change(part: Partial<Columns>) {
    const next = { ...columns, ...part }
    localStorage.setItem(key, JSON.stringify(next))
    setColumns(next)
  }
  return [columns, change]
}
