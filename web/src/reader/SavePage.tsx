import { useState, type FormEvent } from 'react'
import { api, type Item } from '../api'
import type { Words } from '../i18n/words'
import { FileRow } from '../memory/FileRow'
import { useWebPage } from '../memory/useWebPage'
import { Button, Field, Problem } from '../ui'
import { Dialog } from './Dialog'

/** Any web page by its address, or a book or a document, put in Later: to read when there is time, apart from the memory. */
export function SavePage({
  words,
  onSaved,
  onClose,
}: {
  words: Words
  onSaved: (it: Item) => void
  onClose: () => void
}) {
  const [url, setUrl] = useState('')
  const [file, setFile] = useState(false)
  const { take, busy, problem } = useWebPage(words)
  function submit(e: FormEvent) {
    e.preventDefault()
    setFile(false)
    void take(
      () => api.saveForLater(url),
      (r) => onSaved(r.item),
    )
  }
  function bring(f: File) {
    setFile(true)
    void take(
      () => api.saveFile(f),
      (r) => onSaved(r.item),
    )
  }
  return (
    <Dialog title={words.savePage} words={words} onClose={onClose}>
      <form className="flex flex-col gap-5" onSubmit={submit}>
        <Field
          label={words.address}
          value={url}
          onChange={(e) => setUrl(e.target.value)}
          placeholder="https://go.dev/blog/go1.22"
          inputMode="url"
          autoFocus
          data-focus
          required
        />
        <Problem>{problem}</Problem>
        <div className="flex justify-end gap-2">
          <Button onClick={onClose}>{words.cancel}</Button>
          <Button variant="primary" type="submit" disabled={busy || !url.trim()}>
            {busy && !file ? words.keeping : words.save}
          </Button>
        </div>
      </form>
      <FileRow
        label={words.saveFile}
        choose={busy && file ? words.importReading : words.importChoose}
        accept=".epub,.pdf,.md,.markdown,.txt,.html,.htm,application/epub+zip,application/pdf,text/markdown,text/plain,text/html"
        disabled={busy}
        onFiles={([f]) => bring(f)}
      />
    </Dialog>
  )
}
