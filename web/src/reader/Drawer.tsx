import { useEffect, useRef, type ReactNode } from 'react'
import type { Words } from '../i18n/words'

/** A panel that slides in from the left over a scrim, as a modal dialog: Escape or the scrim close it; the content
 * brings its own close button. */
export function Drawer({ words, onClose, children }: { words: Words; onClose: () => void; children: ReactNode }) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const d = ref.current
    // Where showModal is missing (an old browser, the test DOM), the dialog is opened without its modality.
    if (!d || d.open) return
    if (d.showModal) d.showModal()
    else d.setAttribute('open', '')
  }, [])
  return (
    <dialog
      ref={ref}
      onClose={onClose}
      onClick={(e) => e.target === ref.current && onClose()}
      aria-label={words.menu}
      className="m-0 h-dvh max-h-none w-[min(20rem,calc(100vw-3rem))] max-w-none border-r border-default bg-sidebar p-0 text-default shadow-3 backdrop:bg-scrim"
    >
      {children}
    </dialog>
  )
}
