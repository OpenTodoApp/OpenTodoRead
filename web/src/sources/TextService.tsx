import { useEffect, useRef, useState, type FormEvent } from 'react'
import { api, Refusal, type CareSummary, type Source } from '../api'
import type { Words } from '../i18n/words'
import { Button, Field, Problem } from '../ui'

/** The person's own service that gives the whole text of a source's articles. The server tries it before it keeps it. */
export function TextService({
  words,
  source: s,
  onSaved,
}: {
  words: Words
  source: Source
  onSaved: (r: { sources: Source[]; care: CareSummary }) => void
}) {
  const [writing, setWriting] = useState(false)
  const [address, setAddress] = useState(s.textService ?? '')
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const form = useRef<HTMLFormElement>(null)
  // The buttons, and why it was refused, are in sight: the card is often longer than the window.
  useEffect(() => {
    form.current?.scrollIntoView?.({ block: 'nearest' }) // newer browsers answer with a promise, which is no clean-up
  }, [writing, problem])
  async function save(to: string) {
    setBusy(true)
    setProblem('')
    try {
      onSaved(await api.changeSources([s.id], { textService: to }))
      setAddress(to)
      setWriting(false)
    } catch (err) {
      const known = err instanceof Refusal ? words.sourceRefused[err.code] || err.message : ''
      setProblem(known || words.offline)
    } finally {
      setBusy(false)
    }
  }
  return (
    <div className="flex flex-col gap-3 px-3 py-3">
      <div className="flex items-center gap-3">
        <div className="flex min-w-0 flex-1 flex-col">
          <span className="text-meta font-medium text-strong">{words.textService.title}</span>
          {!writing && <span className="truncate text-hint text-muted">{s.textService || words.textService.off}</span>}
        </div>
        {!writing && (
          <Button size="sm" aria-label={`${words.textService.title}: ${words.change}`} onClick={() => setWriting(true)}>
            {words.change}
          </Button>
        )}
      </div>
      {writing && (
        <form
          ref={form}
          className="flex scroll-mb-28 flex-col gap-3 lg:scroll-mb-6"
          onSubmit={(e: FormEvent) => {
            e.preventDefault()
            void save(address.trim())
          }}
        >
          <Field
            label={words.textService.address}
            hint={words.textService.hint}
            value={address}
            onChange={(e) => setAddress(e.target.value)}
            placeholder="https://text.example.com/?url={url}"
            inputMode="url"
            autoComplete="off"
            autoCapitalize="none"
            spellCheck={false}
            autoFocus
          />
          <Problem>{problem}</Problem>
          <div className="flex flex-wrap justify-end gap-2">
            {s.textService && (
              <Button size="sm" variant="ghost" className="me-auto" disabled={busy} onClick={() => void save('')}>
                {words.textService.remove}
              </Button>
            )}
            <Button
              size="sm"
              disabled={busy}
              onClick={() => {
                setAddress(s.textService ?? '')
                setProblem('')
                setWriting(false)
              }}
            >
              {words.cancel}
            </Button>
            <Button
              size="sm"
              variant="primary"
              type="submit"
              disabled={busy || !address.trim() || address.trim() === s.textService}
            >
              {busy ? words.textService.trying : words.save}
            </Button>
          </div>
        </form>
      )}
    </div>
  )
}
