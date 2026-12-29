import { useState } from 'react'

/** The video of the thing on the page: where it was pressed to play from, and where it is now. `watching` is undefined
 * until it is pressed, and for another thing than the one it was pressed in. */
export function useWatch(id: number) {
  const [pressed, setPressed] = useState<{ id: number; from: number; at: number; begun: boolean; press: number }>()
  return {
    /** Each press is a player of its own: the same paragraph again goes back to it. */
    press: `${id} ${pressed?.press}`,
    watching: pressed?.id === id ? pressed : undefined,
    /** Plays from a second; without one, closes it. */
    watch: (from?: number) =>
      setPressed((v) =>
        from === undefined ? undefined : { id, from, at: from, begun: false, press: (v?.press ?? 0) + 1 },
      ),
    heard: (at: number) => setPressed((v) => v && { ...v, at, begun: true }),
  }
}
