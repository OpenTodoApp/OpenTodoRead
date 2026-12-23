import type { Item } from '../api'

/** Whether the article has a sound to listen to. */
export const isEpisode = (item: Item) => !!item.enclosureUrl && !!item.enclosureType?.toLowerCase().startsWith('audio/')

/** Seconds as a player writes them: 31:20, or 1:02:03. */
export function clock(seconds: number): string {
  const s = Math.max(0, Math.floor(seconds))
  const two = (n: number) => String(n).padStart(2, '0')
  const h = Math.floor(s / 3600)
  return h ? `${h}:${two(Math.floor(s / 60) % 60)}:${two(s % 60)}` : `${Math.floor(s / 60)}:${two(s % 60)}`
}
