import type { ReactNode } from 'react'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import { useModal } from '../ui/useModal'

/** A modal dialog in the middle of the screen; Escape closes it. */
export function Dialog({
  title,
  words,
  onClose,
  help,
  children,
}: {
  title: string
  words: Words
  onClose: () => void
  /** Beside the title: the question mark that opens the guide. */
  help?: ReactNode
  children: ReactNode
}) {
  const ref = useModal()
  return (
    <dialog
      ref={ref}
      onClose={onClose}
      aria-label={title}
      className="m-auto w-[min(32rem,calc(100vw-2rem))] rounded-popover border border-default bg-surface p-0 text-default shadow-3 backdrop:bg-scrim"
    >
      <div className="flex flex-col gap-4 p-6">
        <div className="flex items-center justify-between">
          <span className="flex min-w-0 items-center gap-1">
            <h2 className="text-h3 font-semibold text-strong">{title}</h2>
            {help}
          </span>
          <Button variant="ghost" size="sm" className="ui-btn--icon -mr-2" aria-label={words.close} onClick={onClose}>
            <Icon name="x" />
          </Button>
        </div>
        {children}
      </div>
    </dialog>
  )
}
