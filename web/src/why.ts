import { Refusal } from './api'
import type { Words } from './i18n/words'

/** Why the server did not do it: its own words, or what is known when something in front of it answered in its place. */
export function why(e: unknown, words: Words): string {
  if (!(e instanceof Refusal) || e.status === 0) return words.offline
  if (e.message) return e.message
  return e.status === 413 ? words.proxyLarge : words.proxyAnswered(e.status)
}
