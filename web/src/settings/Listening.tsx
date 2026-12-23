import { useEffect, useId, useMemo, useRef, useState } from 'react'
import { api, Refusal, type SoundInput, type SoundService, type SoundServices, type Tried } from '../api'
import { Notice, SaveBar, SettingRow, SettingsSection, useDraft } from '../ui'
import type { PageProps } from './page'
import { Failure, KeyRow, TryRow } from './rows'

type Draft = { url: string; model: string; key?: string }

const draftOf = (s?: SoundService): Draft => ({ url: s?.url ?? '', model: s?.model ?? '' })
const address = (u: string) => u.trim().replace(/\/+$/, '')
const input = (d: Draft): SoundInput => ({ write: { url: d.url.trim(), model: d.model.trim(), key: d.key } })

/** Settings › Listening: the model that writes what is said in an episode. Empty, there is none. */
export function Listening({ words, onNote, onFail }: PageProps) {
  const [services, setServices] = useState<SoundServices | null>(null)
  const saved = useMemo(() => draftOf(services?.write), [services])
  const { draft: d, set, dirty, reset } = useDraft<Draft>(saved)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [trying, setTrying] = useState(false)
  const [tried, setTried] = useState<{ with: string; result?: Tried; problem?: string } | null>(null)
  const fail = useRef(onFail)
  const id = { url: useId(), model: useId(), key: useId() }

  useEffect(() => {
    api.sound().then(setServices, (e) => fail.current(e))
  }, [])
  if (!services) return null

  const signature = JSON.stringify(input(d))
  const result = tried?.with === signature ? tried : null
  const said = (err: unknown) => (err instanceof Refusal && err.message ? err.message : words.offline)

  async function tryIt() {
    setTrying(true)
    try {
      setTried({ with: signature, result: await api.trySound(input(d)) })
    } catch (err) {
      setTried({ with: signature, problem: said(err) })
    } finally {
      setTrying(false)
    }
  }

  async function save() {
    setBusy(true)
    setError('')
    try {
      const now = await api.setSound(input(d))
      setServices(now)
      set({ ...draftOf(now.write), key: undefined }) // a key just written is not shown again
      onNote(words.soundSaved)
    } catch (err) {
      setError(said(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="space-y-8">
      <SettingsSection title={words.writeSection} bare>
        <SettingRow
          label={words.embedAddress}
          description={words.writeAddressHint}
          htmlFor={id.url}
          control={
            <input
              id={id.url}
              className="ui-input"
              value={d.url}
              onChange={(e) => set({ url: e.target.value, key: undefined })}
              placeholder="http://localhost:8000/v1"
              inputMode="url"
              spellCheck={false}
            />
          }
        />
        <SettingRow
          label={words.embedName}
          htmlFor={id.model}
          control={
            <input
              id={id.model}
              className="ui-input"
              value={d.model}
              onChange={(e) => set({ model: e.target.value })}
              placeholder="whisper-large-v3"
              spellCheck={false}
              maxLength={200}
            />
          }
        />
        <KeyRow
          words={words}
          id={id.key}
          value={d.key}
          stored={!!services.write.hasKey && address(d.url) === services.write.url}
          onChange={(key) => set({ key })}
        />
        <TryRow
          words={words}
          disabled={!d.model.trim() || !d.url.trim()}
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
