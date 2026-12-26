import { useState } from 'react'

/** Whether a list shows its articles as cards, as Today and Explore do (it is about the screen, so it is kept on the
 * device). As at first, the list. */
const key = 'otr.cards'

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
