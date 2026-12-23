import { useEffect, useId, useMemo, useRef, useState } from 'react'
import { api, Refusal, type SoundInput, type SoundService, type SoundServices, type Tried } from '../api'
import type { Words } from '../i18n/words'
import { Notice, SaveBar, SettingRow, SettingsSection, useDraft } from '../ui'
import type { PageProps } from './page'
import { Failure, KeyRow, TryRow } from './rows'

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
    <div className="space-y-8">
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

/** One service: where it answers, its model, the voice of one that speaks, the key, and trying it. */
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
  const [trying, setTrying] = useState(false)
  const [tried, setTried] = useState<{ with: string; result?: Tried; problem?: string } | null>(null)
  const id = useId()
  const speaks = kind === 'speak'
  const sent: SoundInput = { [kind]: input(d) }
  const signature = JSON.stringify(sent)
  const result = tried?.with === signature ? tried : null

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
    <SettingsSection title={speaks ? words.speakSection : words.writeSection}>
      <SettingRow
        label={words.embedAddress}
        description={speaks ? words.speakAddressHint : words.writeAddressHint}
        htmlFor={`${id}url`}
        control={field('url', speaks ? 'http://localhost:8880/v1' : 'http://localhost:8000/v1')}
      />
      <SettingRow
        label={words.embedName}
        htmlFor={`${id}model`}
        control={field('model', speaks ? 'kokoro' : 'whisper-large-v3')}
      />
      {speaks && <SettingRow label={words.voice} htmlFor={`${id}voice`} control={field('voice', 'af_heart')} />}
      <KeyRow
        words={words}
        id={`${id}key`}
        value={d.key}
        stored={!!saved.hasKey && address(d.url) === saved.url}
        onChange={(key) => onChange({ key })}
      />
      <TryRow
        words={words}
        disabled={!d.model.trim() || !d.url.trim() || (speaks && !d.voice.trim())}
        trying={trying}
        onTry={() => void tryIt()}
        result={
          result?.problem ? (
            <Notice tone="danger">{result.problem}</Notice>
          ) : result?.result ? (
            <Notice tone={result.result.ok ? 'success' : 'danger'}>
              {result.result.ok ? (
                words.writeWorks(result.result.model) + (dirty ? ` ${words.saveToUse}` : '')
              ) : (
                <Failure words={words} t={result.result} />
              )}
            </Notice>
          ) : null
        }
      />
    </SettingsSection>
  )
}
