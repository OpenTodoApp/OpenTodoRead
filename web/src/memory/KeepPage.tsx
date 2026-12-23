import { useState, type FormEvent } from 'react'
import { api, Refusal, type Kept } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { Button, Field, Problem } from '../ui'

/** Keeps the web page at an address: what is happening, and why it could not. */
export function useKeepPage(words: Words, onKept: (k: Kept) => void) {
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  async function keep(url: string, title = '') {
    setBusy(true)
    setProblem('')
    try {
      onKept((await api.keepPage(url, title)).kept)
    } catch (e) {
      const code = e instanceof Refusal ? e.code : ''
      setProblem(code === 'page_address' ? words.keepPageAddress : (e instanceof Refusal && e.message) || words.offline)
    } finally {
      setBusy(false)
    }
  }
  return { keep, busy, problem }
}

/** Any web page, kept in the memory by its address, whether or not its site is followed. */
export function KeepPage({ words, onKept, onClose }: { words: Words; onKept: (k: Kept) => void; onClose: () => void }) {
  const [url, setUrl] = useState('')
  const { keep, busy, problem } = useKeepPage(words, onKept)
  function submit(e: FormEvent) {
    e.preventDefault()
    void keep(url)
  }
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
    </Dialog>
  )
}
