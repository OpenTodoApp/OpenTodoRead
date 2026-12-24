import { useEffect, useId, useMemo, useRef, useState } from 'react'
import { api, Refusal, type SoundInput, type SoundService, type SoundServices, type Tried } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon, Notice, SaveBar, SegmentedControl, SettingRow, useDraft } from '../ui'
import type { PageProps } from './page'
import { Failure, KeyRow } from './rows'

type Kind = keyof SoundServices
type One = { url: string; model: string; voice: string; key?: string }
type Draft = Record<Kind, One>

const oneOf = (s?: SoundService): One => ({ url: s?.url ?? '', model: s?.model ?? '', voice: s?.voice ?? '' })
const draftOf = (s: SoundServices | null): Draft => ({ write: oneOf(s?.write), speak: oneOf(s?.speak) })
const address = (u: string) => u.trim().replace(/\/+$/, '')
const input = (d: One) => ({ url: d.url.trim(), model: d.model.trim(), voice: d.voice.trim(), key: d.key })
const said = (words: Words, err: unknown) => (err instanceof Refusal && err.message ? err.message : words.offline)

/** Settings › Listening: the model that writes what is said in an episode, and the voice that says an article. Empty,
 * there is none. */
export function Listening({ words, onNote, onFail }: PageProps) {
  const [services, setServices] = useState<SoundServices | null>(null)
  const saved = useMemo(() => draftOf(services), [services])
  const { draft, set, dirty, reset } = useDraft<Draft>(saved)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const fail = useRef(onFail)

  useEffect(() => {
    api.sound().then(setServices, (e) => fail.current(e))
  }, [])
  if (!services) return null

  async function save() {
    setBusy(true)
    setError('')
    try {
      const now = await api.setSound({ write: input(draft.write), speak: input(draft.speak) })
      setServices(now)
      set(draftOf(now)) // a key just written is not shown again
      onNote(words.soundSaved)
    } catch (err) {
      setError(said(words, err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="space-y-4">
      {(['write', 'speak'] as const).map((kind) => (
        <Service
          key={kind}
          words={words}
          kind={kind}
          draft={draft[kind]}
          saved={services[kind]}
          dirty={dirty}
          onChange={(change) => set({ [kind]: { ...draft[kind], ...change } })}
        />
      ))}
      <p className="flex items-start gap-2 px-1 text-meta text-muted">
        <span className="mt-0.5">
          <Icon name="shield-check" size="xs" />
        </span>
        {words.soundAsk}
      </p>
      <SaveBar
        dirty={dirty}
        busy={busy}
        error={error}
        words={{ unsaved: words.unsaved, discard: words.discard, save: words.saveSearch }}
        onSave={() => void save()}
        onDiscard={() => {
          reset()
          setError('')
        }}
      />
    </div>
  )
}

/** Who can do it, with what each needs already known. The last two are a server at home and any other. */
type Preset = { id: string; name?: string; url: string; model: string; voice: string }
const presets: Record<Kind, Preset[]> = {
  write: [
    { id: 'openai', name: 'OpenAI', url: 'https://api.openai.com/v1', model: 'gpt-4o-mini-transcribe', voice: '' },
    { id: 'groq', name: 'Groq', url: 'https://api.groq.com/openai/v1', model: 'whisper-large-v3-turbo', voice: '' },
    { id: 'home', url: 'http://localhost:8000/v1', model: 'whisper-large-v3', voice: '' },
  ],
  speak: [
    { id: 'openai', name: 'OpenAI', url: 'https://api.openai.com/v1', model: 'gpt-4o-mini-tts', voice: 'alloy' },
    { id: 'home', url: 'http://localhost:8880/v1', model: 'kokoro', voice: 'af_heart' },
  ],
}

/** One of the two: what it gives and where it then is, closed until it is set up or changed; open, who does it first,
 * then only what that one needs. */
function Service({
  words,
  kind,
  draft: d,
  saved,
  dirty,
  onChange,
}: {
  words: Words
  kind: Kind
  draft: One
  saved: SoundService
  dirty: boolean
  onChange: (change: Partial<One>) => void
}) {
  const [open, setOpen] = useState(false)
  const [trying, setTrying] = useState(false)
  const [tried, setTried] = useState<{ with: string; result?: Tried; problem?: string } | null>(null)
  const id = useId()
  const speaks = kind === 'speak'
  const sent: SoundInput = { [kind]: input(d) }
  const signature = JSON.stringify(sent)
  const result = tried?.with === signature ? tried : null
  // A provider is known by its address; anything else is a server of the person's.
  const who = presets[kind].find((p) => p.name && p.url === address(d.url))
  const [home, setHome] = useState(false)
  const chosen = who?.id ?? (d.url || home ? 'home' : '')

  async function tryIt() {
    setTrying(true)
    try {
      setTried({ with: signature, result: await api.trySound(sent) })
    } catch (err) {
      setTried({ with: signature, problem: said(words, err) })
    } finally {
      setTrying(false)
    }
  }

  function choose(p: Preset) {
    setHome(!p.name)
    const back = saved.url && (p.name ? saved.url === p.url : !presets[kind].some((x) => x.name && x.url === saved.url))
    onChange(
      back
        ? { ...oneOf(saved), key: undefined }
        : { url: p.name ? p.url : '', model: p.name ? p.model : '', voice: p.name ? p.voice : '', key: undefined },
    )
  }

  const hint = presets[kind].at(-1)!
  const field = (name: 'url' | 'model' | 'voice', placeholder: string) => (
    <input
      id={id + name}
      className="ui-input"
      value={d[name]}
      onChange={(e) => onChange(name === 'url' ? { url: e.target.value, key: undefined } : { [name]: e.target.value })}
      placeholder={placeholder}
      inputMode={name === 'url' ? 'url' : undefined}
      spellCheck={false}
      maxLength={name === 'url' ? undefined : 200}
    />
  )
  return (
    <section
      aria-labelledby={`${id}title`}
      className="rounded-card border border-soft bg-surface px-4 max-lg:rounded-phone-card max-lg:border-0"
    >
      <div className="flex flex-wrap items-start gap-x-5 gap-y-3 py-4">
        <Picture speaks={speaks} on={saved.ready} />
        <div className="min-w-0 flex-1 basis-64">
          <div className="flex flex-wrap items-baseline gap-x-2">
            <h2 id={`${id}title`} className="text-body font-semibold text-strong">
              {speaks ? words.speakSection : words.writeSection}
            </h2>
            <span className={`text-meta ${saved.ready ? 'text-muted' : 'text-faint'}`}>
              {saved.ready ? [saved.model, saved.host].filter(Boolean).join(' · ') : words.soundOff}
            </span>
          </div>
          <p className="mt-1 text-meta leading-relaxed text-muted">{speaks ? words.speakWhat : words.writeWhat}</p>
          <p className="mt-1 text-meta leading-relaxed text-muted">{speaks ? words.speakWhere : words.writeWhere}</p>
        </div>
        <Button size="sm" aria-expanded={open} aria-describedby={`${id}title`} onClick={() => setOpen(!open)}>
          {open ? words.close : saved.ready ? words.soundChange : words.soundSetUp}
        </Button>
      </div>
      {open && (
        <div className="settings-in divide-y divide-soft border-t border-soft">
          <SettingRow
            label={words.soundWho}
            description={chosen === 'home' ? words.soundHomeLine : who?.name ? words.soundKeyLine(who.name) : undefined}
            control={
              <SegmentedControl
                label={words.soundWho}
                options={presets[kind].map((p) => ({ id: p.id, label: p.name ?? words.soundHome }))}
                value={chosen}
                onChange={(v) => choose(presets[kind].find((p) => p.id === v)!)}
              />
            }
          />
          {chosen === 'home' && (
            <SettingRow
              label={words.embedAddress}
              description={speaks ? words.speakAddressHint : words.writeAddressHint}
              htmlFor={`${id}url`}
              control={field('url', hint.url)}
            />
          )}
          {chosen && (
            <>
              <SettingRow label={words.embedName} htmlFor={`${id}model`} control={field('model', hint.model)} />
              {speaks && <SettingRow label={words.voice} htmlFor={`${id}voice`} control={field('voice', hint.voice)} />}
              <KeyRow
                words={words}
                id={`${id}key`}
                value={d.key}
                stored={!!saved.hasKey && address(d.url) === saved.url}
                onChange={(key) => onChange({ key })}
              />
              <div className="flex flex-col gap-3 py-4">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <Button
                    size="sm"
                    disabled={!d.model.trim() || !d.url.trim() || (speaks && !d.voice.trim()) || trying}
                    onClick={() => void tryIt()}
                  >
                    {trying ? words.trying : words.testAI}
                  </Button>
                  {saved.ready && (
                    <Button
                      size="sm"
                      variant="ghost"
                      onClick={() => {
                        setHome(false)
                        onChange({ url: '', model: '', voice: '', key: undefined })
                      }}
                    >
                      {words.turnOff}
                    </Button>
                  )}
                </div>
                {result?.problem ? (
                  <Notice tone="danger">{result.problem}</Notice>
                ) : result?.result ? (
                  <Notice tone={result.result.ok ? 'success' : 'danger'}>
                    {result.result.ok ? (
                      words.writeWorks(result.result.model) + (dirty ? ` ${words.saveToUse}` : '')
                    ) : (
                      <Failure words={words} t={result.result} />
                    )}
                  </Notice>
                ) : null}
              </div>
            </>
          )}
        </div>
      )}
    </section>
  )
}

const wave = [5, 11, 18, 9, 22, 14, 7, 16, 10]

/** What it does, drawn: sound that becomes lines of text, or lines that become sound. */
function Picture({ speaks, on }: { speaks: boolean; on: boolean }) {
  const text = (
    <g className="fill-(--ot-line-strong)">
      <rect x="0" y="3" width="30" height="3" rx="1.5" />
      <rect x="0" y="11" width="26" height="3" rx="1.5" />
      <rect x="0" y="19" width="30" height="3" rx="1.5" />
      <rect x="0" y="27" width="16" height="3" rx="1.5" />
    </g>
  )
  const sound = (
    <g className={on ? 'fill-(--ot-accent-text)' : 'fill-(--ot-muted)'}>
      {wave.map((h, i) => (
        <rect key={i} x={i * 4} y={16.5 - h / 2} width="2" height={h} rx="1" />
      ))}
    </g>
  )
  return (
    <svg viewBox="0 0 96 33" aria-hidden="true" className="mt-1 w-24 shrink-0">
      {speaks ? text : sound}
      <path
        d="M43 16.5h9m-3.5-3.5 3.5 3.5-3.5 3.5"
        className="fill-none stroke-(--ot-faint)"
        strokeWidth="1.5"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <g transform={`translate(${speaks ? 60 : 62})`}>{speaks ? sound : text}</g>
    </svg>
  )
}
