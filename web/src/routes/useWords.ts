import { useEffect, useRef, useState } from 'react'

/** Words changed in place: saved when the person leaves them, also when they leave the page. Emptied where they are
 * needed, they go back to what they were. */
export function useWords(value: string, onSave: (text: string) => void, needed = false) {
  const [draft, setDraft] = useState<string>()
  const save = () => {
    const text = draft?.trim()
    setDraft(undefined)
    if (text !== undefined && text !== value && (text || !needed)) onSave(text)
  }
  const latest = useRef(save)
  useEffect(() => {
    latest.current = save
  })
  useEffect(() => () => latest.current(), [])
  return { text: draft ?? value, setText: setDraft, save }
}
