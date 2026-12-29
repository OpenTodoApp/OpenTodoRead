import { useEffect, useId, useMemo, useState } from 'react'
import {
  api,
  Refusal,
  type AIConfig,
  type AIInput,
  type AIWait,
  type Provider,
  type SummaryPrompt,
  type Tried,
} from '../api'
import {
  Button,
  Chip,
  hueOf,
  Icon,
  Notice,
  SaveBar,
  Select,
  SettingRow,
  SettingsSection,
  Switch,
  useDraft,
  type IconName,
} from '../ui'
import { LanguageSelect } from '../reader/LanguageSelect'
import { summaryChoices, summaryLanguage, translationChoices, translationLanguage } from '../reader/languages'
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
}

function draftOf(c: AIConfig | null): Draft {
  if (!c?.provider || c.provider === 'demo') return { provider: 'anthropic', model: providers[0].model, baseUrl: '' }
  return { provider: c.provider, model: c.model, baseUrl: c.baseUrl }
}

/** The analyses of new articles are switches: they are kept at once, apart from the form. */
type Analyses = Pick<AIConfig, 'tag' | 'collect'>

const input = (d: Draft, { tag, collect }: Analyses): AIInput => ({
  ...d,
  model: d.model.trim(),
  baseUrl: d.baseUrl.trim(),
  tag,
  collect,
})

export function AI({ words, demo, onNote, onFail }: PageProps) {
  const [config, setConfig] = useState<AIConfig | null>(null)
  const saved = useMemo(() => draftOf(config), [config])
  const { draft: d, set, dirty, reset } = useDraft<Draft>(saved)
  // The instructions for summaries are saved with the rest, but on their own: they are there without an AI too.
  const [summaries, setSummaries] = useState<SummaryPrompt | null>(null)
  const savedPrompt = useMemo(() => ({ prompt: summaries?.prompt ?? '' }), [summaries])
  const { draft: p, set: setPrompt, dirty: promptDirty, reset: resetPrompt } = useDraft(savedPrompt)
  const [language, setLanguage] = useState(summaryLanguage.get)
  const [into, setInto] = useState(translationLanguage.get)
  // How long to wait for the model has a setting of its own: it stays when the AI changes.
  const [wait, setWait] = useState<AIWait | null>(null)
  const savedWait = useMemo(() => ({ minutes: wait?.minutes ?? 0 }), [wait])
  const { draft: t, set: setMinutes, dirty: waitDirty, reset: resetWait } = useDraft(savedWait)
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
    language: useId(),
    into: useId(),
    wait: useId(),
  }

  useEffect(() => {
    api.ai().then(setConfig, () => setConfig(off))
    api.summaryPrompt().then(setSummaries, onFail)
    api.aiWait().then(setWait, onFail)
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

  const now = config ?? off
  const signed = (values: Draft) => JSON.stringify([input(values, off), t.minutes])
  const signature = signed(d)
  const result = tried?.with === signature ? tried : null

  async function tryIt(values = d) {
    setTrying(true)
    const sig = signed(values)
    try {
      setTried({ with: sig, ...(await api.tryAI(input(values, now), t.minutes || undefined)) })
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
        const kept = await api.setSummaryPrompt(p.prompt)
        setSummaries(kept)
        setPrompt({ prompt: kept.prompt }) // trimmed, or Read's own when it was empty
      }
      if (waitDirty) setWait(await api.setAIWait(t.minutes))
      if (dirty) {
        const c = await api.setAI(input(d, now))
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

  async function analyse(change: Partial<Analyses>) {
    setConfig({ ...now, ...change }) // at once under the finger; back if the server refuses
    try {
      setConfig(await api.setAI(input(saved, { ...now, ...change })))
    } catch (err) {
      setConfig(now)
      onFail(err)
    }
  }

  const needsAddress = d.provider === 'compatible' || d.provider === 'ollama'
  const keySaved = config?.provider === d.provider && config.hasKey
  const unsaved = dirty ? ` ${words.saveToUse}` : ''

  return (
    <div className="space-y-8">
      <SettingsSection title={words.modelSection} description={words.aiBody}>
        {now.ready && (
          <SettingRow
            label={words.aiOn}
            description={words.aiOnLine}
            control={
              <Button
                size="sm"
                onClick={() =>
                  api.deleteAI().then(() => {
                    setConfig(off)
                    setTried(null)
                  }, onFail)
                }
              >
                {words.turnOff}
              </Button>
            }
            inline
          />
        )}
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
        {wait && (needsAddress || wait.minutes !== wait.choices[0]) && (
          <SettingRow
            label={words.aiWait}
            htmlFor={id.wait}
            control={
              <Select id={id.wait} value={t.minutes} onChange={(e) => setMinutes({ minutes: Number(e.target.value) })}>
                {wait.choices.map((m) => (
                  <option key={m} value={m}>
                    {words.aiWaits(m)}
                  </option>
                ))}
              </Select>
            }
          />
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

      <SettingsSection
        title={words.readingSection}
        description={config && !now.ready ? words.readingNeeds : words.readingHint}
      >
        <Analysis
          icon="users"
          label={words.tagNew}
          line={words.tagLine}
          samples={words.tagSamples}
          checked={now.tag}
          disabled={!now.ready}
          onChange={(tag) => void analyse({ tag })}
        />
        <Analysis
          icon="tag"
          label={words.collectNew}
          line={words.collectLine}
          samples={words.collectSamples}
          checked={now.collect}
          disabled={!now.ready}
          onChange={(collect) => void analyse({ collect })}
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
          <SettingRow
            label={words.summaryDefaultLanguage}
            description={words.summaryDefaultHint}
            htmlFor={id.language}
            control={
              <LanguageSelect
                words={words}
                choices={summaryChoices}
                id={id.language}
                value={language}
                onChoose={(choice) => {
                  summaryLanguage.set(choice)
                  setLanguage(choice)
                }}
              />
            }
          />
        </SettingsSection>
      )}

      {now.ready && (
        <SettingsSection title={words.translationsSection}>
          <SettingRow
            label={words.translateInto}
            description={words.summaryDefaultHint}
            htmlFor={id.into}
            control={
              <LanguageSelect
                words={words}
                choices={translationChoices}
                id={id.into}
                value={into}
                onChoose={(choice) => {
                  translationLanguage.set(choice)
                  setInto(choice)
                }}
              />
            }
          />
        </SettingsSection>
      )}

      <SettingsSection title={words.searchSection}>
        <EmbeddingRow words={words} />
      </SettingsSection>

      <SaveBar
        dirty={dirty || promptDirty || waitDirty}
        busy={busy}
        error={error}
        words={{ unsaved: words.unsaved, discard: words.discard, save: words.saveAI }}
        onSave={() => void save()}
        onDiscard={() => {
          reset()
          resetPrompt()
          resetWait()
          setError('')
        }}
      />
    </div>
  )
}

/** Something the AI does on its own when articles arrive: what it finds, shown, and its switch. */
export function Analysis({
  icon,
  label,
  line,
  samples,
  checked,
  disabled,
  onChange,
}: {
  icon: IconName
  label: string
  line: string
  samples: string[]
  checked: boolean
  disabled: boolean
  onChange: (on: boolean) => void
}) {
  return (
    <div className="flex items-start gap-3 py-4">
      <span className={`flex h-5 shrink-0 items-center ${checked ? 'text-accent' : 'text-muted'}`}>
        <Icon name={icon} />
      </span>
      <div className="min-w-0 flex-1">
        <p className="text-body font-medium text-strong">{label}</p>
        <p className="mt-1 text-meta text-muted">{line}</p>
        <p aria-hidden="true" className={`mt-2 flex flex-wrap gap-1.5 ${checked ? '' : 'grayscale'}`}>
          {samples.map((s, i) => (
            <Chip key={s} hue={hueOf(s)} temporary={icon === 'tag' && i === samples.length - 1}>
              {s}
            </Chip>
          ))}
        </p>
      </div>
      <Switch checked={checked} disabled={disabled} onChange={onChange} label={label} hideLabel />
    </div>
  )
}
