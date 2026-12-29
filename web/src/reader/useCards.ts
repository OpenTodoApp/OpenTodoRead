import { useState } from 'react'

/** Whether a list shows its articles as cards, as Today and Explore do (it is about the screen, so it is kept on the
 * device). As at first, the list. */
const key = 'otr.cards'

/** The cards of a list: as many columns as its own width holds (not the window's: an article may be open beside it). */
export const cardsGrid =
  'grid content-start gap-3 px-3 pb-6 pt-2 grid-cols-[repeat(auto-fill,minmax(min(100%,21rem),1fr))] lg:gap-x-6 lg:gap-y-2 lg:px-1'

function read(): boolean {
  try {
    return localStorage.getItem(key) === 'true'
  } catch {
    return false
  }
}

export function useCards(): [boolean, (on: boolean) => void] {
  const [cards, setCards] = useState(read)
  function change(on: boolean) {
    try {
      localStorage.setItem(key, on ? 'true' : 'false')
    } catch {
      /* no room, or not allowed: it still applies until the app is closed */
    }
    setCards(on)
  }
  return [cards, change]
}
