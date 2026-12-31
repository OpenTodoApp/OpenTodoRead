import { useState } from 'react'
import { useWide } from '../settings/route'

/** How a list shows its articles: as rows with their picture, as cards as Today and Explore do, or on one line each, to
 * look through many. It is about the screen, so it is kept on the device. */
export type Look = 'rows' | 'cards' | 'compact'

/** The cards of a list: as many columns as its own width holds (not the window's: an article may be open beside it). */
export const cardsGrid =
  'grid content-start gap-y-3 px-2 pb-6 grid-cols-[repeat(auto-fill,minmax(min(100%,21rem),1fr))] lg:gap-y-4 lg:px-1'

const keys = { list: 'otr.look', library: 'otr.look.library' }

function read(where: keyof typeof keys): Look {
  // The library is where something is looked for among many.
  const first = where === 'library' ? 'compact' : 'rows'
  try {
    const was = where === 'list' && localStorage.getItem('otr.cards') === 'true' ? 'cards' : first // before 0.13
    return (localStorage.getItem(keys[where]) as Look | null) ?? was
  } catch {
    return first
  }
}

/** The look of the lists, or of the library, and changing it: the one asked for again goes back to rows. One line for each
 * is for a computer: a phone has no room for it. */
export function useLook(where: keyof typeof keys): [Look, (look: Look) => void] {
  const [chosen, setChosen] = useState(() => read(where))
  const wide = useWide()
  function turn(look: Look) {
    const to = look === chosen ? 'rows' : look
    try {
      localStorage.setItem(keys[where], to)
    } catch {
      /* no room, or not allowed: it still applies until the app is closed */
    }
    setChosen(to)
  }
  return [chosen === 'compact' && !wide ? 'rows' : chosen, turn]
}
