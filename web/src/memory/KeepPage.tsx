import { useState, type FormEvent } from 'react'
import { api, type Imported, type Kept } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { Button, Field, Problem } from '../ui'
import { FileRow } from './FileRow'
import { ImportSaved } from './ImportSaved'
import { useWebPage } from './useWebPage'

/** Any web page, kept in the memory by its address, whether or not its site is followed; or what was saved or
 * highlighted in another app, from the file it gave, or the two of a Reader library. */
export function KeepPage({
  words,
  onKept,
  onImported,
  onClose,
}: {
  words: Words
  onKept: (k: Kept) => void
  onImported: (r: Imported) => void
  onClose: () => void
}) {
  const [url, setUrl] = useState('')
  const [files, setFiles] = useState<File[]>()
  const { take, busy, problem } = useWebPage(words)
  function submit(e: FormEvent) {
    e.preventDefault()
    void take(
      () => api.keepPage(url),
      (r) => onKept(r.kept),
    )
  }
  if (files) return <ImportSaved words={words} files={files} onImported={onImported} onClose={onClose} />
  return (
    <Dialog
      title={words.keepPage}
      words={words}
      onClose={onClose}
      help={<HelpLink words={words} page="memory" topic={words.memory} />}
    >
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
            {busy ? words.keeping : words.keep}
          </Button>
        </div>
      </form>
      <FileRow
        label={words.importSaved}
        choose={words.importChoose}
        accept=".zip,.csv,.txt,application/zip,text/csv,text/plain"
        multiple
        onFiles={setFiles}
      />
    </Dialog>
  )
}
