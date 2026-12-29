import { useEffect, useId, useRef, useState, type FormEvent } from 'react'
import { api, Refusal, type Engine, type EngineId } from '../api'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { Button, Field, Icon, Problem, SegmentedControl } from '../ui'

/** The engines, and where each gives a key. */
const engines: { id: EngineId; label: string; keys?: string }[] = [
  { id: 'tavily', label: 'Tavily', keys: 'https://app.tavily.com' },
  { id: 'brave', label: 'Brave', keys: 'https://api-dashboard.search.brave.com' },
  { id: 'exa', label: 'Exa', keys: 'https://dashboard.exa.ai/api-keys' },
  { id: 'searxng', label: 'SearXNG' },
]

const nameOf = (id: string) => engines.find((e) => e.id === id)?.label ?? ''

/** What went wrong, in the person's language where the app knows the reason. */
export const problemOf = (words: Words, code: string) => words.find.problem[code] ?? words.offline

/** Sets up the search engine with the person's own key: one press tries it and, if it answers, keeps it. */
export function WebEngine({
  words,
  engine,
  searching = false,
  onChange,
}: {
  words: Words
  /** The engine as it is set up now. */
  engine: Engine
  /** A search waits for it. */
  searching?: boolean
  onChange: (engine: Engine) => void
}) {
  const [id, setId] = useState<EngineId>(engine.engine || 'tavily')
  const [key, setKey] = useState('')
  const [url, setUrl] = useState(engine.url ?? '')
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const line = useId()
  const chosen = engines.find((e) => e.id === id)!
  const inUse = engine.ready && engine.engine === id
  const written = (chosen.keys ? key : url).trim()
  /** Nothing new to try: the engine is in use as it is here. */
  const kept = chosen.keys ? !written : written === engine.url

  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setProblem('')
    const sent = chosen.keys ? { engine: id, ...(key.trim() && { key: key.trim() }) } : { engine: id, url: url.trim() }
    try {
      await api.tryEngine(sent)
      onChange(await api.setEngine(sent))
      setKey('')
    } catch (err) {
      setProblem(problemOf(words, err instanceof Refusal ? err.code : 'offline'))
    } finally {
      setBusy(false)
    }
  }
  async function off() {
    setBusy(true)
    try {
      await api.removeEngine()
      onChange({ engine: '', hasKey: false, ready: false })
    } catch {
      setProblem(words.offline)
    } finally {
      setBusy(false)
    }
  }

  const disconnect = (
    <Button variant="ghost" size="sm" className="max-lg:min-h-11" disabled={busy} onClick={() => void off()}>
      {words.find.off}
    </Button>
  )
  return (
    <form className="flex flex-col gap-4" onSubmit={(e) => void submit(e)}>
      <SegmentedControl
        className="w-full"
        label={words.find.engine}
        options={engines}
        value={id}
        onChange={(to) => {
          setId(to)
          setProblem('')
        }}
      />
      <p className="max-lg:min-h-[2lh] text-meta leading-relaxed text-muted">
        <span id={line}>{words.find.line[id]}</span>{' '}
        {chosen.keys && (
          <a
            href={chosen.keys}
            target="_blank"
            rel="noreferrer"
            className="whitespace-nowrap text-accent underline underline-offset-2"
          >
            {words.find.getKey(chosen.label)} <Icon name="external-link" size="xs" className="inline" />
          </a>
        )}
      </p>
      {chosen.keys ? (
        <Field
          label={words.apiKey}
          type="password"
          autoComplete="off"
          value={key}
          placeholder={inUse ? words.keyStored : words.keyPaste}
          onChange={(e) => setKey(e.target.value)}
          aria-describedby={line}
        />
      ) : (
        <Field
          label={words.find.searxngAddress}
          value={url}
          placeholder="http://localhost:8888"
          inputMode="url"
          autoCapitalize="none"
          spellCheck={false}
          onChange={(e) => setUrl(e.target.value)}
          aria-describedby={line}
        />
      )}
      <Problem>{problem}</Problem>
      {inUse && kept && !searching && !problem ? (
        <div className="flex items-center justify-between gap-3">
          <p role="status" className="flex min-w-0 items-center gap-2 text-body text-default">
            <Icon name="check" size="sm" className="shrink-0 text-success" /> {words.find.connected(nameOf(id))}
          </p>
          {disconnect}
        </div>
      ) : (
        <div className="flex items-center justify-end gap-2">
          {inUse && disconnect}
          <Button variant="primary" type="submit" className="max-lg:min-h-11" disabled={busy || !(written || inUse)}>
            {busy ? words.find.connecting : searching ? words.find.connectAndSearch : words.find.connect}
          </Button>
        </div>
      )}
    </form>
  )
}

/** The engine, asked for when somebody searches without one: then the search goes on by itself. */
export function EngineDialog({
  words,
  engine,
  searching,
  onClose,
  onReady,
}: {
  words: Words
  engine?: Engine
  /** A search waits for it. */
  searching: boolean
  onClose: () => void
  onReady: () => void
}) {
  const [now, setNow] = useState<Engine | null>(engine ?? null)
  useEffect(() => {
    if (!now) api.engine().then(setNow, () => setNow({ engine: '', hasKey: false, ready: false }))
  }, [now])
  const ready = !!now
  const lead = useRef<HTMLParagraphElement>(null)
  // Where to start: the key on a computer; on a phone the words, so that the keyboard does not hide the engines.
  useEffect(() => {
    if (!ready) return
    const wide = window.matchMedia?.('(min-width: 64rem)').matches
    ;(wide ? lead.current?.parentElement?.querySelector<HTMLElement>('input:not([type=radio])') : lead.current)?.focus()
  }, [ready])
  return (
    <Dialog title={words.find.engine} words={words} onClose={onClose}>
      <p ref={lead} tabIndex={-1} className="text-body text-default outline-none">
        {words.find.lead}
      </p>
      {now && (
        <WebEngine
          words={words}
          engine={now}
          searching={searching}
          onChange={(e) => {
            setNow(e)
            if (e.ready) onReady()
          }}
        />
      )}
    </Dialog>
  )
}
