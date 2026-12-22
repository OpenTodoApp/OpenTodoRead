import type { ReactNode } from 'react'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import { useModal } from '../ui/useModal'

/** A modal dialog in the middle of the screen; Escape closes it. A sheet comes from the bottom on a phone and closes with a
 * tap outside it too. */
export function Dialog({
  title,
  words,
  onClose,
  help,
  sheet = false,
  children,
}: {
  title: string
  words: Words
  onClose: () => void
  /** Beside the title: the question mark that opens the guide. */
  help?: ReactNode
  sheet?: boolean
  children: ReactNode
}) {
  const ref = useModal()
  return (
    <dialog
      ref={ref}
      onClose={onClose}
      aria-label={title}
      onClick={sheet ? (e) => e.target === ref.current && onClose() : undefined}
      className={`m-auto rounded-popover border border-default bg-surface p-0 text-default shadow-3 backdrop:bg-scrim ${
        sheet
          ? 'w-[min(26rem,calc(100vw-2rem))] max-lg:mb-0 max-lg:w-full max-lg:max-w-none max-lg:rounded-b-none max-lg:border-x-0 max-lg:border-b-0 max-lg:pb-[env(safe-area-inset-bottom)]'
          : 'w-[min(32rem,calc(100vw-2rem))]'
      }`}
    >
      <div className="flex flex-col gap-4 p-6">
        {/* A sheet's title is an article's, which may take two lines. */}
        <div className={`flex justify-between ${sheet ? 'items-start gap-3' : 'items-center'}`}>
          <span className="flex min-w-0 items-center gap-1">
            <h2 className="text-h3 font-semibold text-strong">{title}</h2>
            {help}
          </span>
          <Button
            variant="ghost"
            size="sm"
            className={`ui-btn--icon -mr-2 ${sheet ? '-mt-1' : ''}`}
            aria-label={words.close}
            onClick={onClose}
          >
            <Icon name="x" />
          </Button>
        </div>
        {children}
      </div>
    </dialog>
  )
}
