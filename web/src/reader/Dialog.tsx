import { useEffect, useRef, type ReactNode } from 'react'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'

/** A modal dialog in the middle of the screen; Escape closes it. */
export function Dialog({
  title,
  words,
  onClose,
  children,
}: {
  title: string
  words: Words
  onClose: () => void
  children: ReactNode
}) {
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
      aria-label={title}
      className="m-auto w-[min(32rem,calc(100vw-2rem))] rounded-popover border border-default bg-surface p-0 text-default shadow-3 backdrop:bg-scrim"
    >
      <div className="flex flex-col gap-4 p-6">
        <div className="flex items-center justify-between">
          <h2 className="text-h3 font-semibold text-strong">{title}</h2>
          <Button variant="ghost" size="sm" className="ui-btn--icon -mr-2" aria-label={words.close} onClick={onClose}>
            <Icon name="x" />
          </Button>
        </div>
        {children}
      </div>
    </dialog>
  )
}
