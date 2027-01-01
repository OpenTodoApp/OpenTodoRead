import { createContext, useContext, useSyncExternalStore } from 'react'
import type { Run, Sitting } from './sitting'

/** What the person goes through in the time they have; null outside the app, as in a story. */
export const SittingContext = createContext<Sitting | null>(null)

const never = () => () => {}
const none = () => null

export function useSitting(): { sitting: Sitting | null; run: Run | null } {
  const sitting = useContext(SittingContext)
  return { sitting, run: useSyncExternalStore(sitting?.watch ?? never, sitting?.shown ?? none) }
}
