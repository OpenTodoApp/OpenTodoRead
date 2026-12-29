import { createContext, useContext, useSyncExternalStore } from 'react'
import type { Queue, QueueShown } from './queue'

/** The app's queue, and going to its page; null outside the app, as in a story. */
export const QueueContext = createContext<{ queue: Queue; open: () => void } | null>(null)

const nothing: QueueShown = { items: [], known: false, stops: false, failed: 0 }
const never = () => () => {}
const none = () => nothing

export function useQueue() {
  const at = useContext(QueueContext)
  const shown = useSyncExternalStore(at?.queue.watch ?? never, at?.queue.shown ?? none)
  return { ...shown, queue: at?.queue, openQueue: at?.open }
}
