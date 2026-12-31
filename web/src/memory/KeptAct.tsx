import { useState } from 'react'
import type { Kept } from '../api'
import type { Words } from '../i18n/words'
import { KeptMenu } from '../reader/KeptMenu'
import { Button, Icon } from '../ui'

/** The bookmark at the end of the row of something kept, lit as on an article's row, with the same menu: its note, its
 * collections, and the way out of the memory. */
export function KeptAct({
  kept: k,
  words,
  demo,
  onOpen,
  onChanged,
}: {
  kept: Kept
  words: Words
  demo?: boolean
  /** Opens it, to see a highlight. */
  onOpen: () => void
  /** Its collections changed, or it was taken out. */
  onChanged: () => void
}) {
  const [menu, setMenu] = useState<{ wide: boolean }>()
  return (
    <span
      role="group"
      aria-label={words.decisions(k.title)}
      className="relative z-raised shrink-0 has-aria-expanded:z-overlay"
    >
      <Button
        variant="ghost"
        size="sm"
        className="entry-key text-accent"
        aria-label={words.kept}
        data-on
        aria-expanded={!!menu}
        onClick={() =>
          setMenu(menu ? undefined : { wide: globalThis.matchMedia?.('(min-width: 1024px)').matches ?? true })
        }
      >
        <Icon name="bookmark" size="sm" className="fill-current" />
      </Button>
      {menu && (
        <KeptMenu
          words={words}
          keptId={k.id}
          wide={menu.wide}
          demo={demo}
          atEnd
          onForgotten={() => {
            setMenu(undefined)
            onChanged()
          }}
          onPlaced={onChanged}
          onProblem={() => {}} // the list says what is saved
          onMark={onOpen}
          onClose={() => setMenu(undefined)}
        />
      )}
    </span>
  )
}
