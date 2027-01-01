import { useState } from 'react'
import type { Words } from '../i18n/words'
import { Button, Icon, type IconName } from '../ui'
import { Dialog } from './Dialog'

/** One thing a list can do or be, by its name. */
export type ListAct = {
  icon: IconName
  label: string
  /** For one that is on or off. */
  on?: boolean
  /** Only beside a computer's sidebar. */
  wide?: boolean
  /** Only on a phone: a computer has a button for it. */
  narrow?: boolean
  keys?: string
  /** A line comes before it: it takes something away. */
  apart?: boolean
  run: () => void
}

/** The dots at the top of a list: what can be done with the whole of it, each by name instead of a row of icons. With
 * another icon and name, another button's menu. */
export function ListMenu({
  words,
  title,
  acts,
  icon = 'ellipsis',
  label = words.listOptions,
}: {
  words: Words
  title: string
  acts: ListAct[]
  icon?: IconName
  label?: string
}) {
  const [open, setOpen] = useState(false)
  if (acts.length === 0) return null
  return (
    <>
      <Button
        variant="ghost"
        size="sm"
        className={`ui-btn--icon max-lg:size-11 ${acts.every((a) => a.wide) ? 'max-lg:hidden' : ''} ${acts.every((a) => a.narrow) ? 'lg:hidden' : ''}`}
        aria-label={label}
        aria-haspopup="dialog"
        onClick={() => setOpen(true)}
      >
        <Icon name={icon} />
      </Button>
      {open && (
        <Dialog title={title} words={words} onClose={() => setOpen(false)} menu>
          <ul className="-mx-2">
            {acts.map((a) => (
              <li
                key={a.label}
                className={`${a.wide ? 'max-lg:hidden' : a.narrow ? 'lg:hidden' : ''} ${a.apart ? 'mt-1 border-t border-soft pt-1' : ''}`}
              >
                <button
                  type="button"
                  aria-pressed={a.on}
                  aria-keyshortcuts={a.keys}
                  onClick={() => {
                    setOpen(false)
                    a.run()
                  }}
                  className="flex min-h-9 w-full cursor-pointer items-center gap-3 rounded-control px-2 text-left text-body text-default hover:bg-hover max-lg:min-h-11 pointer-coarse:min-h-11"
                >
                  <Icon name={a.icon} size="sm" className={a.on ? 'text-accent' : 'text-muted'} />
                  <span className="flex-1">{a.label}</span>
                  {a.on && <Icon name="check" size="sm" className="text-accent" />}
                </button>
              </li>
            ))}
          </ul>
        </Dialog>
      )}
    </>
  )
}
