import { useLayoutEffect, useMemo, useState } from 'react'
import { keyPresses, type Handlers } from './press'
import { shortcutsWith, type Scope, type Shortcut, type ShortcutId } from './shortcuts'
import { useAppearance } from '../theme/appearance'

/** Every shortcut with this person's keys. */
export function useShortcuts(): Shortcut[] {
  const own = useAppearance()?.keys
  return useMemo(() => shortcutsWith(own), [own])
}

/** The first key of one, for the name shown over its button. */
export function useKeyOf(id: ShortcutId): string | undefined {
  return useShortcuts().find((s) => s.id === id)?.keys[0]
}

/** Listens to the keys. They follow what is on the screen at once: a second s right after the first finds the article
 * kept. */
export function useKeys(here: Scope, handlers: Handlers) {
  const [press] = useState(keyPresses)
  const shortcuts = useShortcuts()
  useLayoutEffect(() => {
    const onKey = (e: KeyboardEvent) => press(e, here, handlers, shortcuts)
    addEventListener('keydown', onKey)
    return () => removeEventListener('keydown', onKey)
  })
}
