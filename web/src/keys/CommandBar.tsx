import { useEffect, useId, useRef, useState, type KeyboardEvent } from 'react'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Icon, Kbd } from '../ui'
import { useModal } from '../ui/useModal'
import { find, type Command } from './commands'
import { ShortcutKeys } from './ShortcutKeys'
import { shortcuts } from './shortcuts'

/** The command bar, as OpenTodo's: one field that goes to any place by its name and runs any command. The articles
 * are searched with /, not here. */
export function CommandBar({
  words,
  commands,
  start = '',
  onClose,
}: {
  words: Words
  commands: Command[]
  /** What is typed at first (the workbench shows results with it). */
  start?: string
  onClose: () => void
}) {
  const ref = useModal()
  const list = useRef<HTMLDivElement>(null)
  const id = useId()
  const [typed, setTyped] = useState(start)
  const [chosen, setChosen] = useState(0)
  const rows = find(commands, typed)
  // The commands follow what is read in the background: the chosen row is always one that is there.
  const at = Math.min(chosen, rows.length - 1)

  useEffect(() => {
    list.current?.querySelector('[aria-selected=true]')?.scrollIntoView?.({ block: 'nearest' })
  }, [at, typed])

  /** The bar is gone before the command runs, which may open a dialog of its own. */
  function run(c: Command) {
    onClose()
    c.run()
  }

  function onKeyDown(e: KeyboardEvent) {
    if (e.nativeEvent.isComposing) return
    const none = rows.length === 0
    const step = { ArrowDown: 1, ArrowUp: -1 }[e.key]
    if (none && (step || e.key === 'Enter')) return e.preventDefault()
    if (step) setChosen((at + step + rows.length) % rows.length)
    else if (e.key === 'Enter') run(rows[at])
    else if (e.key.toLowerCase() === 'k' && (e.metaKey || e.ctrlKey)) onClose()
    else return
    e.preventDefault()
  }

  return (
    <dialog
      ref={ref}
      onClose={onClose}
      aria-label={words.commandBar.title}
      onClick={(e) => e.target === ref.current && onClose()}
      className="mx-auto mt-[12vh] w-[min(38rem,calc(100vw-2rem))] rounded-popover border border-default bg-surface p-0 text-default shadow-3 backdrop:bg-scrim max-lg:mt-4"
    >
      <div className="flex max-h-[min(30rem,70dvh)] flex-col">
        <label className="flex h-12 shrink-0 items-center gap-3 border-b border-soft px-4 text-faint">
          <Icon name="search" />
          <input
            data-focus
            role="combobox"
            aria-expanded={rows.length > 0}
            aria-controls={`${id}-list`}
            aria-activedescendant={rows.length > 0 ? `${id}-${at}` : undefined}
            aria-autocomplete="list"
            aria-label={words.commandBar.title}
            placeholder={words.commandBar.hint}
            autoComplete="off"
            maxLength={200}
            value={typed}
            onChange={(e) => {
              setTyped(e.target.value)
              setChosen(0)
            }}
            onKeyDown={onKeyDown}
            className="min-w-0 flex-1 bg-transparent text-body text-default outline-none placeholder:text-faint"
          />
        </label>
        {rows.length === 0 && (
          <p role="status" className="px-4 py-3 text-body text-muted">
            {words.noResults}
          </p>
        )}
        <div
          ref={list}
          id={`${id}-list`}
          role="listbox"
          aria-label={words.commandBar.title}
          className={`min-h-0 flex-1 overflow-y-auto p-2 ${rows.length === 0 ? 'hidden' : ''}`}
        >
          {rows.map((c, i) => (
            <div key={c.id} role="presentation">
              {c.group !== rows[i - 1]?.group && (
                <p role="presentation" className="px-2 pt-2 pb-1 text-meta font-semibold text-muted">
                  {words.commandBar.groups[c.group]}
                </p>
              )}
              <div
                id={`${id}-${i}`}
                role="option"
                aria-selected={i === at}
                onPointerMove={() => i !== at && setChosen(i)}
                onClick={() => run(c)}
                className={`flex min-h-9 cursor-pointer items-center gap-3 rounded-control px-2 text-body max-lg:min-h-11 ${i === at ? 'bg-selected text-strong' : ''}`}
              >
                <Icon name={c.icon} className="text-muted" />
                <span className="min-w-0 flex-1 truncate">{c.label}</span>
                {c.kind && <span className="shrink-0 text-meta text-muted">{c.kind}</span>}
                {c.shortcut && (
                  <ShortcutKeys keys={shortcuts.find((s) => s.id === c.shortcut)!.keys.slice(0, 1)} words={words} />
                )}
              </div>
            </div>
          ))}
        </div>
        <div className="flex h-10 shrink-0 items-center gap-4 border-t border-soft px-4 text-hint text-muted">
          <span className="flex items-center gap-1.5 max-lg:hidden">
            <Kbd>↑</Kbd>
            <Kbd>↓</Kbd>
            {words.commandBar.choose}
          </span>
          <span className="flex items-center gap-1.5 max-lg:hidden">
            <Kbd>{words.keyEnter}</Kbd>
            {words.commandBar.run}
          </span>
          <span className="ml-auto">
            <HelpLink words={words} page="deciding" topic={words.commandBar.title} />
          </span>
        </div>
      </div>
    </dialog>
  )
}
