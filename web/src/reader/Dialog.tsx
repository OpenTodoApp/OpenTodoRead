import { useState, type ReactNode } from 'react'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import { besideOpener } from '../ui/opener'
import { useModal } from '../ui/useModal'

/** A modal dialog in the middle of the screen; Escape closes it. On a phone every dialog comes from the bottom, as
 * OpenTodo's sheets do (phone-look); a sheet also closes with a tap outside it. A menu is a sheet that, on a computer,
 * opens beside the button that asked for it and leaves the page in sight. */
export function Dialog({
  title,
  words,
  onClose,
  help,
  sheet: asSheet = false,
  menu = false,
  wide = false,
  children,
}: {
  title: string
  words: Words
  onClose: () => void
  /** Beside the title: the question mark that opens the guide. */
  help?: ReactNode
  sheet?: boolean
  menu?: boolean
  /** Room for two columns. */
  wide?: boolean
  children: ReactNode
}) {
  const ref = useModal()
  const sheet = asSheet || menu
  const [beside] = useState(() => (menu ? besideOpener() : undefined))
  if (beside) {
    const { max, ...at } = beside
    return (
      <dialog
        ref={ref}
        onClose={onClose}
        aria-label={title}
        onClick={(e) => e.target === ref.current && onClose()}
        style={{ inset: 'auto', ...at, maxHeight: max }}
        className="menu-in fixed m-0 w-72 overflow-y-auto rounded-card border border-default bg-pop p-0 text-default shadow-3 backdrop:bg-transparent"
      >
        <div className="flex flex-col gap-2 px-4 py-3">
          <h2 className="line-clamp-2 text-meta font-semibold text-muted">{title}</h2>
          {children}
        </div>
      </dialog>
    )
  }
  return (
    <dialog
      ref={ref}
      onClose={onClose}
      aria-label={title}
      onClick={sheet ? (e) => e.target === ref.current && onClose() : undefined}
      className={`m-auto rounded-popover border border-default bg-surface p-0 text-default shadow-3 backdrop:bg-scrim max-lg:mb-0 max-lg:max-h-[92dvh] max-lg:w-full max-lg:max-w-none max-lg:rounded-t-phone-card max-lg:rounded-b-none max-lg:border-x-0 max-lg:border-b-0 max-lg:pb-[env(safe-area-inset-bottom)] ${
        sheet
          ? 'w-[min(26rem,calc(100vw-2rem))]'
          : wide
            ? 'w-[min(46rem,calc(100vw-2rem))]'
            : 'w-[min(32rem,calc(100vw-2rem))]'
      }`}
    >
      <div aria-hidden className="mx-auto mt-2 h-1 w-9 rounded-full bg-(--ot-line-strong) lg:hidden" />
      <div className="flex flex-col gap-4 p-6 max-lg:px-5 max-lg:pt-3">
        {/* A sheet's title is an article's, which may take two lines. */}
        <div className={`flex justify-between ${sheet ? 'items-start gap-3' : 'items-center'}`}>
          <span className="flex min-w-0 items-center gap-1">
            <h2 className="text-h3 font-semibold text-strong">{title}</h2>
            {help}
          </span>
          <Button
            variant="ghost"
            size="sm"
            className={`ui-btn--icon -mr-2 max-lg:size-11 ${sheet ? '-mt-1 max-lg:-mt-2.5' : ''}`}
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
