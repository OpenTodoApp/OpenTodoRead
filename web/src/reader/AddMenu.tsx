import { useRef } from 'react'
import type { Words } from '../i18n/words'
import { ListMenu } from './ListMenu'
import { FILES, pasted } from './pasted'
import type { Brought } from './SavePage'

/** The plus of the sidebar, from anywhere: to follow something, which goes on bringing articles, or to save one thing
 * to read. */
export function AddMenu({
  words,
  onFollow,
  onSave,
}: {
  words: Words
  onFollow: () => void
  /** With what was chosen or copied; empty to write an address or a text. */
  onSave: (brought: Brought) => void
}) {
  const files = useRef<HTMLInputElement>(null)
  return (
    <>
      <ListMenu
        words={words}
        title={words.add}
        icon="plus"
        label={words.add}
        acts={[
          { icon: 'rss', label: words.addFollow, run: onFollow },
          { icon: 'globe', label: words.addSave, run: () => onSave({}) },
          { icon: 'upload', label: words.addFiles, run: () => files.current?.click() },
          { icon: 'clipboard-paste', label: words.addPaste, run: () => void pasted().then(onSave) },
        ]}
      />
      <input
        ref={files}
        type="file"
        multiple
        hidden
        accept={FILES}
        aria-label={words.addFiles}
        onChange={(e) => {
          const chosen = [...(e.target.files ?? [])]
          e.target.value = '' // so that the same one can be chosen again
          if (chosen.length > 0) onSave({ files: chosen })
        }}
      />
    </>
  )
}
