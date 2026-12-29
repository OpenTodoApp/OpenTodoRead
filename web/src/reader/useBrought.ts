import { useEffect, useEffectEvent, useState } from 'react'
import type { Brought } from './SavePage'

const writing = (at: EventTarget | null) =>
  at instanceof Element &&
  !!at.closest('input, textarea, select, [contenteditable=""], [contenteditable="true"], dialog')

/** Files dropped anywhere on the app, and what is pasted outside a field: both are something to save. It says whether
 * files are over the app, to show that they can be let go. */
export function useBrought(off: boolean, onBrought: (b: Brought) => void): boolean {
  const [over, setOver] = useState(false)
  const bring = useEffectEvent(onBrought)
  useEffect(() => {
    if (off) return
    const files = (e: DragEvent) => !!e.dataTransfer?.types.includes('Files')
    const drag = (e: DragEvent) => {
      if (!files(e)) return
      e.preventDefault() // or the browser opens the file in place of the app
      setOver(true)
    }
    const leave = (e: DragEvent) => {
      if (!e.relatedTarget) setOver(false)
    }
    const drop = (e: DragEvent) => {
      if (!files(e)) return
      e.preventDefault()
      setOver(false)
      const all = [...(e.dataTransfer?.files ?? [])]
      if (all.length > 0 && !document.querySelector('dialog[open]')) bring({ files: all })
    }
    const paste = (e: ClipboardEvent) => {
      // A page may take what is its own first, as Appearance does with a theme.
      if (e.defaultPrevented || writing(e.target) || document.querySelector('dialog[open]') || !e.clipboardData) return
      const text = e.clipboardData.getData('text/plain')
      const all = [...e.clipboardData.files]
      if (text.trim()) bring({ text })
      else if (all.length > 0) bring({ files: all })
    }
    window.addEventListener('dragover', drag)
    window.addEventListener('dragleave', leave)
    window.addEventListener('drop', drop)
    window.addEventListener('paste', paste)
    return () => {
      window.removeEventListener('dragover', drag)
      window.removeEventListener('dragleave', leave)
      window.removeEventListener('drop', drop)
      window.removeEventListener('paste', paste)
    }
  }, [off])
  return over
}
