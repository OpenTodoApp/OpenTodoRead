import { useEffect, useId, useMemo, useRef, useState } from 'react'
import { api, Refusal, type Engine, type SearchInput, type SearchModel, type SearchUse, type Tried } from '../api'
import { WebEngine } from '../discover/WebEngine'
import { Notice, SaveBar, SegmentedControl, SettingRow, SettingsSection, useDraft } from '../ui'
import type { PageProps } from './page'
import { namesOf } from './EmbeddingRow'
import { Failure, KeyRow, TryRow } from './rows'

type Draft = { use: SearchUse; url: string; model: string; key?: string }

const draftOf = (m: SearchModel | null): Draft => ({
  use: m?.use ?? 'builtin',
  url: m?.url ?? '',
  model: m?.model ?? '',
})

const input = (d: Draft): SearchInput =>
  d.use === 'external' ? { use: d.use, url: d.url.trim(), model: d.model.trim(), key: d.key } : { use: d.use }
const address = (u: string) => u.trim().replace(/\/+$/, '')

/** Settings › Search: what makes the vectors that search by meaning, chosen per server, and how many are ready. */
export function Search({ words, demo, onNote, onFail }: PageProps) {
  const [model, setModel] = useState<SearchModel | null>(null)
  const saved = useMemo(() => draftOf(model), [model])
  const { draft: d, set, dirty, reset } = useDraft<Draft>(saved)
  const [engine, setEngine] = useState<Engine | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [tried, setTried] = useState<{ with: string; result?: Tried; problem?: string } | null>(null)
  const [trying, setTrying] = useState(false)
  const fail = useRef(onFail)
  const id = { url: useId(), model: useId(), key: useId() }

  useEffect(() => {
    api.search().then(setModel, (e) => fail.current(e))
    api.engine().then(setEngine, (e) => fail.current(e))
  }, [])
  // While vectors are being made, how far it got is read again every few seconds.
  const making = model ? model.articles.done < model.articles.all || model.kept.done < model.kept.all : false
  useEffect(() => {
    if (!making) return
    const t = setInterval(() => api.search().then(setModel, () => {}), 4000)
    return () => clearInterval(t)
  }, [making])

  if (!model) return null

  const names = namesOf(words)
  const choices = (['builtin', 'external', 'words'] as const).map((id) => ({ id, label: names[id] }))
  const line = { builtin: words.builtinLine, external: words.externalLine, words: words.wordsLine }
  const signature = JSON.stringify(input(d))
  const result = tried?.with === signature ? tried : null
  const keySaved = Boolean(model.hasKey) && model.use === 'external' && address(d.url) === model.url
  const done = model.articles.done + model.kept.done
  const all = model.articles.all + model.kept.all

  async function tryIt() {
    setTrying(true)
    const sig = JSON.stringify(input(d))
    try {
      setTried({ with: sig, result: await api.trySearch(input(d)) })
    } catch (err) {
      setTried({ with: sig, problem: err instanceof Refusal && err.message ? err.message : words.offline })
    } finally {
      setTrying(false)
    }
  }

  async function save() {
    setBusy(true)
    setError('')
    try {
      const now = await api.setSearch(input(d))
      setModel(now)
      set({ ...draftOf(now), key: undefined }) // a key just written is not shown again
      onNote(words.searchSaved)
    } catch (err) {
      setError(err instanceof Refusal && err.message ? err.message : words.offline)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="space-y-8">
      <SettingsSection title={words.searchSection} description={words.searchBody}>
        <SettingRow
          label={words.searchUse}
          description={demo ? `${line[model.use]} ${words.searchDemo}` : line[d.use]}
          control={
            demo ? (
              <span className="text-body text-strong">{model.use === 'external' ? model.model : names[model.use]}</span>
            ) : (
              <SegmentedControl
                options={choices}
                value={d.use}
                onChange={(use) => set({ use })}
                label={words.searchUse}
              />
            )
          }
        />
        {!demo && d.use === 'external' && (
          <>
            <SettingRow
              label={words.embedAddress}
              description={words.embedAddressHint}
              htmlFor={id.url}
              control={
                <input
                  id={id.url}
                  className="ui-input"
                  value={d.url}
                  onChange={(e) => set({ url: e.target.value, key: undefined })}
                  placeholder="http://localhost:11434/v1"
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
                  placeholder="embeddinggemma"
                  spellCheck={false}
                  maxLength={200}
                />
              }
            />
            <KeyRow words={words} id={id.key} value={d.key} stored={keySaved} onChange={(key) => set({ key })} />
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
                      words.embedWorks(result.result.model, result.result.dims ?? 0) +
                      (dirty ? ` ${words.saveToUse}` : '')
                    ) : (
                      <Failure words={words} t={result.result} />
                    )}
                  </Notice>
                ) : null
              }
            />
          </>
        )}
        <SettingRow
          label={words.vectors}
          description={
            done < all ? words.vectorsMaking(done, all) : words.vectorsDone(model.articles.all, model.kept.all)
          }
          control={
            done < all ? (
              <div
                role="progressbar"
                aria-label={words.vectors}
                aria-valuemin={0}
                aria-valuemax={all}
                aria-valuenow={done}
                className="h-1.5 w-40 overflow-hidden rounded-full bg-sunken"
              >
                <div
                  className="h-full rounded-full bg-accent transition-[width] duration-500"
                  style={{ width: `${Math.round((done / Math.max(1, all)) * 100)}%` }}
                />
              </div>
            ) : null
          }
        />
      </SettingsSection>
      {!demo && (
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
      )}
      {!demo && engine && (
        <SettingsSection title={words.find.title} description={words.find.lead}>
          <div className="py-4">
            <WebEngine words={words} engine={engine} onChange={setEngine} />
          </div>
        </SettingsSection>
      )}
    </div>
  )
}
