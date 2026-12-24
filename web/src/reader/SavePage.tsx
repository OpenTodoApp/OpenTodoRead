import { useState, type FormEvent } from 'react'
import { api, type Item } from '../api'
import type { Words } from '../i18n/words'
import { useWebPage } from '../memory/useWebPage'
import { Button, Field, Problem } from '../ui'
import { Dialog } from './Dialog'

/** Any web page, put in Later by its address: to read when there is time, apart from the memory. */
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
  const { take, busy, problem } = useWebPage(words)
  function submit(e: FormEvent) {
    e.preventDefault()
    void take(
      () => api.saveForLater(url),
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
            {busy ? words.keeping : words.save}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}
