import { useState } from 'react'
import type { Kept } from '../api'
import type { Words } from '../i18n/words'
import { CollectMenu } from '../reader/DecideMenus'
import { Dialog } from '../reader/Dialog'
import { ChoosingBar } from '../reader/SelectionBar'
import { Button } from '../ui'

/** What can be done with many things kept: putting them in a collection, and taking them out of the memory. */
export function KeptBar({
  words,
  ids,
  shown,
  collections,
  busy,
  onAll,
  onDo,
  onDone,
}: {
  words: Words
  ids: ReadonlySet<number>
  /** Those on the screen, chosen or not. */
  shown: Kept[]
  collections: string[]
  busy?: boolean
  onAll: () => void
  /** Says whether it was done. */
  onDo: (what: { do: 'label' | 'unlabel'; label: string } | { do: 'forget' }) => Promise<boolean>
  onDone: () => void
}) {
  const [menu, setMenu] = useState<'collect' | 'forget'>()
  const close = () => setMenu(undefined)
  const w = words.many
  const n = ids.size
  const chosen = shown.filter((k) => ids.has(k.id))
  // Of those not on the screen nothing is known.
  const within =
    n > 0 && chosen.length === n ? collections.filter((c) => chosen.every((k) => k.collections.includes(c))) : []
  return (
    <ChoosingBar
      words={words}
      n={n}
      busy={busy}
      onAll={onAll}
      onDone={onDone}
      acts={[
        { icon: 'layers', label: words.toCollection, short: w.collection, menu: true, run: () => setMenu('collect') },
        { icon: 'trash-2', label: words.forget, short: words.forget, menu: true, run: () => setMenu('forget') },
      ]}
    >
      {menu === 'collect' && (
        <Dialog title={words.toCollection} words={words} onClose={close} menu>
          <div className="-mx-2">
            <CollectMenu
              words={words}
              collections={collections}
              chosen={within}
              about={{ kept: [...ids] }}
              onChoose={(label, on) => {
                close()
                return onDo({ do: on ? 'label' : 'unlabel', label })
              }}
              onClose={close}
            />
          </div>
        </Dialog>
      )}
      {menu === 'forget' && (
        <Dialog title={w.forgetAsk(n)} words={words} onClose={close}>
          <p className="text-body text-muted">{w.forgetBody}</p>
          <div className="flex flex-wrap justify-end gap-2">
            <Button onClick={close}>{words.cancel}</Button>
            <Button
              variant="danger"
              onClick={() => {
                close()
                void onDo({ do: 'forget' })
              }}
            >
              {words.forget}
            </Button>
          </div>
        </Dialog>
      )}
    </ChoosingBar>
  )
}
