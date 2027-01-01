import { useEffect, useState, type ClipboardEvent, type DragEvent, type FormEvent, type KeyboardEvent } from 'react'
import { api, type Item } from '../api'
import type { Words } from '../i18n/words'
import { FileButton } from '../memory/FileRow'
import { useWebPage } from '../memory/useWebPage'
import { Button, Field, Problem } from '../ui'
import { Dialog } from './Dialog'
import { asFile, FILES, isAddress, named } from './pasted'

/** What was brought to Read from outside: files dropped on it or pasted, or a text. */
export type Brought = { files?: File[]; text?: string }

/** Any web page by its address, a text, a picture, a book or a document, put in Later: to read when there is time, apart
 * from the memory. */
export function SavePage({
  words,
  brought,
  collections = [],
  collection: into = '',
  onSaved,
  onClose,
}: {
  words: Words
  brought?: Brought
  collections?: string[]
  /** The collection one is in: what is saved from there goes there. */
  collection?: string
  onSaved: (it: Item) => void
  onClose: () => void
}) {
  const [text, setText] = useState(brought?.text ?? '')
  const [collection, setCollection] = useState(into)
  const [file, setFile] = useState(false)
  const { take, busy, problem } = useWebPage(words)
  const address = isAddress(text)
  const [over, setOver] = useState(false)

  /** Saves one after the other, each in the collection: a problem stops there. */
  async function save(asks: (() => Promise<{ item: Item }>)[]) {
    let last: Item | undefined
    for (const ask of asks) {
      const { item } = await ask()
      if (collection.trim()) await api.label(item.id, collection.trim(), true)
      last = item
    }
    return last
  }
  function take1(asks: (() => Promise<{ item: Item }>)[]) {
    void take(
      () => save(asks),
      (it) => it && onSaved(it),
    )
  }
  function submit(e?: FormEvent) {
    e?.preventDefault()
    if (busy || !text.trim()) return
    setFile(false)
    take1([() => (address ? api.saveForLater(text.trim()) : api.saveFile(asFile(text)))])
  }
  function bring(files: File[]) {
    setFile(true)
    take1(files.map((f) => () => api.saveFile(named(f, words.pictureOf(new Date())))))
  }
  function paste(e: ClipboardEvent) {
    const files = [...e.clipboardData.files]
    // A text copied from a document may come with a picture of itself: the text is what one wants.
    if (files.length === 0 || e.clipboardData.getData('text/plain')) return
    e.preventDefault()
    bring(files)
  }
  /** Files let go anywhere on the window. */
  const drop = {
    onDragOver: (e: DragEvent) => e.dataTransfer.types.includes('Files') && (e.preventDefault(), setOver(true)),
    onDragLeave: (e: DragEvent) => !e.currentTarget.contains(e.relatedTarget as Node | null) && setOver(false),
    onDrop: (e: DragEvent) => {
      e.preventDefault()
      setOver(false)
      const files = [...e.dataTransfer.files]
      if (files.length > 0 && !busy) bring(files)
    },
  }
  function key(e: KeyboardEvent) {
    if (e.key === 'Enter' && (address || e.ctrlKey || e.metaKey) && !e.shiftKey) {
      e.preventDefault()
      submit()
    }
  }
  useEffect(() => {
    // Files dropped on the page are taken as the dialog opens: the external system is the server.
    // oxlint-disable-next-line react/set-state-in-effect
    if (brought?.files?.length) bring(brought.files)
    // Once, for what it opened with.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  return (
    <Dialog title={words.savePage} words={words} onClose={onClose}>
      <div className="flex flex-col gap-5" {...drop}>
        <form className="flex flex-col gap-5" onSubmit={submit} onPaste={paste}>
          <label className="flex flex-col gap-1.5">
            <span className="text-meta font-medium text-default">{words.addressOrText}</span>
            <textarea
              className="ui-input [field-sizing:content] max-h-72 min-h-10 resize-none"
              rows={text.includes('\n') ? 6 : 1}
              value={text}
              onChange={(e) => setText(e.target.value)}
              onKeyDown={key}
              placeholder="https://go.dev/blog/go1.22"
              autoFocus
              data-focus
              required
            />
          </label>
          <Field
            label={words.saveIn}
            value={collection}
            onChange={(e) => setCollection(e.target.value)}
            list="save-collections"
          />
          <datalist id="save-collections">
            {collections.map((c) => (
              <option key={c} value={c} />
            ))}
          </datalist>
          <Problem>{problem}</Problem>
          <div className="flex justify-end gap-2">
            <Button onClick={onClose}>{words.cancel}</Button>
            <Button variant="primary" type="submit" disabled={busy || !text.trim()}>
              {busy && !file ? words.keeping : words.save}
            </Button>
          </div>
        </form>
        <div
          className={`flex flex-col items-center gap-3 rounded-card border border-dashed p-5 text-center ${over ? 'border-accent bg-accent-soft' : 'border-default'}`}
        >
          <p className="text-body text-default pointer-coarse:hidden">{words.dropFiles}</p>
          <FileButton
            className="ui-btn--secondary ui-btn--md max-lg:min-h-11"
            accept={FILES}
            disabled={busy}
            multiple
            onFiles={bring}
          >
            {busy && file ? words.importReading : words.chooseFiles}
          </FileButton>
          <p className="text-meta text-muted">{words.fileKinds}</p>
        </div>
      </div>
    </Dialog>
  )
}
