import { useState } from 'react'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { Button, Notice } from '../ui'
import type { ThemeDocument } from './kit/theme-kit.js'
import { Swatches, useLook } from './ThemeCards'

/** The themes a file, a paste or a link brought: one, or one for light and one for dark. Nothing is kept before the
 * person says so. */
export function AddTheme({
  words,
  docs,
  full,
  onAdd,
  onClose,
}: {
  words: Words
  docs: ThemeDocument[]
  /** There is no room for them. */
  full: boolean
  onAdd: (use: boolean) => Promise<void>
  onClose: () => void
}) {
  const [busy, setBusy] = useState(false)
  const add = (use: boolean) => {
    setBusy(true)
    void onAdd(use).finally(() => setBusy(false))
  }
  return (
    <Dialog title={words.addThemes(docs.length)} words={words} onClose={onClose} sheet>
      <ul className={`grid gap-3 ${docs.length > 1 ? 'grid-cols-2' : ''}`}>
        {docs.map((d) => (
          <Brought key={d.kind} words={words} doc={d} />
        ))}
      </ul>
      {full && <Notice tone="warning">{words.themesFull}</Notice>}
      <div className="flex flex-wrap justify-end gap-2">
        <Button disabled={busy || full} onClick={() => add(false)}>
          {words.add}
        </Button>
        <Button variant="primary" data-focus disabled={busy || full} onClick={() => add(true)}>
          {words.addAndUse}
        </Button>
      </div>
    </Dialog>
  )
}

function Brought({ words, doc }: { words: Words; doc: ThemeDocument }) {
  const low = useLook(doc)?.low ?? 0
  return (
    <li className="flex min-w-0 flex-col gap-2 rounded-card border border-default p-3">
      <Swatches kind={doc.kind} doc={doc} />
      <div className="min-w-0">
        <p className="truncate text-body font-medium text-strong">{doc.name}</p>
        <p className="truncate text-meta text-muted">
          {doc.kind === 'light' ? words.modeLight : words.modeDark}
          {doc.author && ` · ${words.themeBy(doc.author)}`}
        </p>
        {low > 0 && <p className="mt-1 text-meta font-medium text-warning">{words.themeLow(low)}</p>}
      </div>
    </li>
  )
}
