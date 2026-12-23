import { useEffect, useId, useMemo, useState } from 'react'
import { api, Refusal, type AIConfig, type AIInput, type Provider, type SummaryPrompt, type Tried } from '../api'
import { Button, Notice, SaveBar, Select, SettingRow, SettingsSection, Switch, useDraft } from '../ui'
import { EmbeddingRow } from './EmbeddingRow'
import type { PageProps } from './page'
import { Failure, KeyRow, PromptField, TryRow } from './rows'

const providers: { id: Provider; name: string; model: string }[] = [
  { id: 'anthropic', name: 'Anthropic', model: 'claude-opus-5-5' },
  { id: 'openai', name: 'OpenAI', model: '' },
  { id: 'gemini', name: 'Google Gemini', model: '' },
  { id: 'ollama', name: 'Ollama', model: 'llama3.2' },
  { id: 'compatible', name: 'OpenAI-compatible', model: '' },
]
const off: AIConfig = {
  provider: '',
  baseUrl: '',
  model: '',
  hasKey: false,
  ready: false,
  tag: false,
  collect: false,
  embed: 'builtin',
}

/** What the page edits, as OpenTodo's assistant settings: a key left undefined keeps the saved one, '' removes it. */
type Draft = {
  provider: Provider
  model: string
  baseUrl: string
  key?: string
  tag: boolean
  collect: boolean
}

function draftOf(c: AIConfig | null): Draft {
  if (!c?.provider || c.provider === 'demo')
    return { provider: 'anthropic', model: providers[0].model, baseUrl: '', tag: false, collect: false }
  return {
    provider: c.provider,
    model: c.model,
    baseUrl: c.baseUrl,
    tag: c.tag,
    collect: c.collect,
  }
}

const input = (d: Draft): AIInput => ({ ...d, model: d.model.trim(), baseUrl: d.baseUrl.trim() })

export function AI({ words, demo, onNote, onFail }: PageProps) {
  const [config, setConfig] = useState<AIConfig | null>(null)
  const saved = useMemo(() => draftOf(config), [config])
  const { draft: d, set, dirty, reset } = useDraft<Draft>(saved)
  // The instructions for summaries are saved with the rest, but on their own: they are there without an AI too.
  const [summaries, setSummaries] = useState<SummaryPrompt | null>(null)
  const savedPrompt = useMemo(() => ({ prompt: summaries?.prompt ?? '' }), [summaries])
  const { draft: p, set: setPrompt, dirty: promptDirty, reset: resetPrompt } = useDraft(savedPrompt)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  // The last try, and the values it tried: a result is shown only while the values on screen are the same.
  const [tried, setTried] = useState<{ with: string; chat?: Tried; problem?: string } | null>(null)
  const [trying, setTrying] = useState(false)
  const id = {
    provider: useId(),
    model: useId(),
    url: useId(),
    key: useId(),
    prompt: useId(),
  }

  useEffect(() => {
    api.ai().then(setConfig, () => setConfig(off))
    api.summaryPrompt().then(setSummaries, onFail)
    // Once, when the page opens: onFail is a new function on every render of the settings.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  if (demo)
    return (
      <SettingsSection title={words.modelSection}>
        <SettingRow label={words.ai} description={words.aiDemo} />
        <EmbeddingRow words={words} />
      </SettingsSection>
    )

  const signature = JSON.stringify(input(d))
  const result = tried?.with === signature ? tried : null

  async function tryIt(values = d) {
    setTrying(true)
    const sig = JSON.stringify(input(values))
    try {
      setTried({ with: sig, ...(await api.tryAI(input(values))) })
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
      if (promptDirty) {
        const now = await api.setSummaryPrompt(p.prompt)
        setSummaries(now)
        setPrompt({ prompt: now.prompt }) // trimmed, or Read's own when it was empty
      }
      if (dirty) {
        const c = await api.setAI(input(d))
        setConfig(c)
        // What was saved is tried at once, where it is shown: no need to reload to know it works.
        void tryIt(draftOf(c))
      }
      onNote(words.aiSaved)
    } catch (err) {
      setError(err instanceof Refusal && err.message ? err.message : words.offline)
    } finally {
      setBusy(false)
    }
  }

  const needsAddress = d.provider === 'compatible' || d.provider === 'ollama'
  const keySaved = config?.provider === d.provider && config.hasKey
  const unsaved = dirty ? ` ${words.saveToUse}` : ''

  return (
    <div className="space-y-8">
      <SettingsSection title={words.modelSection} description={words.aiBody}>
        <SettingRow
          label={words.provider}
          htmlFor={id.provider}
          control={
            <Select
              id={id.provider}
              value={d.provider}
              onChange={(e) => {
                const p = e.target.value as Provider
                const same = p === saved.provider
                set({
                  provider: p,
                  model: same ? saved.model : (providers.find((x) => x.id === p)?.model ?? ''),
                  baseUrl: same ? saved.baseUrl : '',
                  key: undefined,
                })
              }}
            >
              {providers.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))}
            </Select>
          }
        />
        <SettingRow
          label={words.model}
          htmlFor={id.model}
          control={
            <input
              id={id.model}
              className="ui-input"
              value={d.model}
              onChange={(e) => set({ model: e.target.value })}
              spellCheck={false}
              maxLength={200}
            />
          }
        />
        {needsAddress && (
          <SettingRow
            label={words.baseUrl}
            description={words.baseUrlHint}
            htmlFor={id.url}
            control={
              <input
                id={id.url}
                className="ui-input"
                value={d.baseUrl}
                onChange={(e) => set({ baseUrl: e.target.value })}
                placeholder={d.provider === 'ollama' ? 'http://localhost:11434/v1' : 'https://…/v1'}
                inputMode="url"
                spellCheck={false}
              />
            }
          />
        )}
        {d.provider !== 'ollama' && (
          <KeyRow words={words} id={id.key} value={d.key} stored={keySaved} onChange={(key) => set({ key })} />
        )}
        <TryRow
          words={words}
          disabled={!d.model.trim()}
          trying={trying}
          onTry={() => void tryIt()}
          result={
            result?.problem ? (
              <Notice tone="danger">{result.problem}</Notice>
            ) : result?.chat ? (
              <Notice tone={result.chat.ok ? 'success' : 'danger'}>
                {result.chat.ok ? (
                  words.aiWorks(result.chat.model) + unsaved
                ) : (
                  <Failure words={words} t={result.chat} />
                )}
              </Notice>
            ) : null
          }
        />
      </SettingsSection>

      {summaries && (
        <SettingsSection title={words.summariesSection} description={words.summaryPromptHint}>
          <div className="py-4">
            <PromptField
              id={id.prompt}
              label={words.summaryPrompt}
              value={p.prompt}
              onChange={(prompt) => setPrompt({ prompt })}
            />
            {p.prompt.trim() !== summaries.default && (
              <Button size="sm" className="mt-3" onClick={() => setPrompt({ prompt: summaries.default })}>
                {words.summaryPromptBack}
              </Button>
            )}
          </div>
        </SettingsSection>
      )}

      <SettingsSection title={words.searchSection}>
        <EmbeddingRow words={words} />
      </SettingsSection>

      <SettingsSection title={words.readingSection}>
        <SettingRow
          label={words.tagNew}
          description={words.tagLine}
          control={<Switch checked={d.tag} onChange={(tag) => set({ tag })} label={words.tagNew} hideLabel />}
          inline
        />
        <SettingRow
          label={words.collectNew}
          description={words.collectLine}
          control={
            <Switch checked={d.collect} onChange={(collect) => set({ collect })} label={words.collectNew} hideLabel />
          }
          inline
        />
      </SettingsSection>

      {config?.ready && (
        <div className="flex justify-end">
          <Button
            variant="danger"
            onClick={() =>
              api.deleteAI().then(() => {
                setConfig(off)
                setTried(null)
              }, onFail)
            }
          >
            {words.turnOff}
          </Button>
        </div>
      )}
      <SaveBar
        dirty={dirty || promptDirty}
        busy={busy}
        error={error}
        words={{ unsaved: words.unsaved, discard: words.discard, save: words.saveAI }}
        onSave={() => void save()}
        onDiscard={() => {
          reset()
          resetPrompt()
          setError('')
        }}
      />
    </div>
  )
}
