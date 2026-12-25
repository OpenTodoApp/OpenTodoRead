import { useLayoutEffect, useState } from 'react'
import { keyPresses, type Handlers } from './press'
import type { Scope } from './shortcuts'

/** Listens to the keys. They follow what is on the screen at once: a second s right after the first finds the article
 * kept. */
export function useKeys(here: Scope, handlers: Handlers) {
  const [press] = useState(keyPresses)
  useLayoutEffect(() => {
    const onKey = (e: KeyboardEvent) => press(e, here, handlers)
    addEventListener('keydown', onKey)
    return () => removeEventListener('keydown', onKey)
  })
}
