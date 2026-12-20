import { useEffect, useId, useMemo, useState } from 'react'
import { api, Refusal, type AIConfig, type AIInput, type Provider, type Tried } from '../api'
import type { Words } from '../i18n/words'
import { Button, Notice, SaveBar, Select, SettingRow, SettingsSection, Switch, useDraft } from '../ui'
import type { PageProps } from './page'

const providers: { id: Provider; name: string; model: string }[] = [
  { id: 'anthropic', name: 'Anthropic', model: 'claude-opus-5-5' },
  { id: 'openai', name: 'OpenAI', model: '' },
  { id: 'gemini', name: 'Google Gemini', model: '' },
  { id: 'ollama', name: 'Ollama', model: 'llama3.2' },
  { id: 'compatible', name: 'OpenAI-compatible', model: '' },
]
const off: AIConfig = { provider: '', baseUrl: '', model: '', hasKey: false, ready: false, tag: false, embed: 'words' }

/** What the page edits, as OpenTodo's assistant settings: a key left undefined keeps the saved one, '' removes it. */
type Draft = {
  provider: Provider
  model: string
  baseUrl: string
  key?: string
  tag: boolean
  embedModel: string
  embedUrl: string
  embedKey?: string
}

function draftOf(c: AIConfig | null): Draft {
  if (!c?.provider || c.provider === 'demo')
    return { provider: 'anthropic', model: providers[0].model, baseUrl: '', tag: false, embedModel: '', embedUrl: '' }
  return {
    provider: c.provider,
    model: c.model,
    baseUrl: c.baseUrl,
    tag: c.tag,
    embedModel: c.embed === 'words' ? '' : c.embed,
    embedUrl: c.embedUrl ?? '',
  }
}

const input = (d: Draft): AIInput => ({ ...d, model: d.model.trim(), baseUrl: d.baseUrl.trim() })
const address = (u: string) => u.trim().replace(/\/+$/, '')

export function AI({ words, me, demo, onNote, onFail }: PageProps) {
  const owner = me.role === 'owner' && !demo
  const [config, setConfig] = useState<AIConfig | null>(null)
  const saved = useMemo(() => draftOf(config), [config])
  const { draft: d, set, dirty, reset } = useDraft<Draft>(saved)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  // The last try, and the values it tried: a result is shown only while the values on screen are the same.
  const [tried, setTried] = useState<{ with: string; chat?: Tried; embed?: Tried; problem?: string } | null>(null)
  const [trying, setTrying] = useState(false)
  const id = {
    provider: useId(),
    model: useId(),
    url: useId(),
    key: useId(),
    embed: useId(),
    embedUrl: useId(),
    embedKey: useId(),
  }

  useEffect(() => {
    api.ai().then(setConfig, () => setConfig(off))
  }, [])

  const name = (p: string) => providers.find((x) => x.id === p)?.name ?? p
  if (!owner)
    return (
      <SettingsSection title={words.modelSection}>
        <SettingRow
          label={words.ai}
          description={
            config?.provider === 'demo'
              ? words.aiDemo
              : config?.ready
                ? words.aiMember(name(config.provider), config.model)
                : words.aiNone
          }
        />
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
      const c = await api.setAI(input(d))
      setConfig(c)
      onNote(words.aiSaved)
      // What was saved is tried at once, where it is shown: no need to reload to know it works.
      void tryIt(draftOf(c))
    } catch (err) {
      setError(err instanceof Refusal && err.message ? err.message : words.offline)
    } finally {
      setBusy(false)
    }
  }

  const needsAddress = d.provider === 'compatible' || d.provider === 'ollama'
  const keySaved = config?.provider === d.provider && config.hasKey
  const embedKeySaved = Boolean(config?.hasEmbedKey) && address(d.embedUrl) === config?.embedUrl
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

      <SettingsSection title={words.embedding} description={words.embeddingLine}>
        <SettingRow
          label={words.embedModel}
          description={words.embedHint}
          htmlFor={id.embed}
          control={
            <input
              id={id.embed}
              className="ui-input"
              value={d.embedModel}
              onChange={(e) => set({ embedModel: e.target.value })}
              placeholder={
                d.provider === 'ollama' || d.provider === 'anthropic' ? 'nomic-embed-text' : 'text-embedding-3-small'
              }
              spellCheck={false}
              maxLength={200}
            />
          }
        />
        {d.embedModel.trim() !== '' && (
          <SettingRow
            label={words.embedUrl}
            description={words.embedUrlHint}
            htmlFor={id.embedUrl}
            control={
              <input
                id={id.embedUrl}
                className="ui-input"
                value={d.embedUrl}
                onChange={(e) => set({ embedUrl: e.target.value, embedKey: undefined })}
                placeholder="http://localhost:11434/v1"
                inputMode="url"
                spellCheck={false}
              />
            }
          />
        )}
        {d.embedModel.trim() !== '' && d.embedUrl.trim() !== '' && (
          <KeyRow
            words={words}
            id={id.embedKey}
            value={d.embedKey}
            stored={embedKeySaved}
            onChange={(embedKey) => set({ embedKey })}
          />
        )}
        {d.embedModel.trim() !== '' && (
          <TryRow
            words={words}
            disabled={!d.model.trim()}
            trying={trying}
            onTry={() => void tryIt()}
            result={
              result?.problem ? (
                <Notice tone="danger">{result.problem}</Notice>
              ) : result?.embed ? (
                <Notice tone={result.embed.ok ? 'success' : 'danger'}>
                  {result.embed.ok ? (
                    words.embedWorks(result.embed.model, result.embed.dims ?? 0) + unsaved
                  ) : (
                    <Failure words={words} t={result.embed} />
                  )}
                </Notice>
              ) : null
            }
          />
        )}
      </SettingsSection>

      <SettingsSection title={words.readingSection}>
        <SettingRow
          label={words.tagNew}
          description={words.tagLine}
          control={<Switch checked={d.tag} onChange={(tag) => set({ tag })} label={words.tagNew} hideLabel />}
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
        dirty={dirty}
        busy={busy}
        error={error}
        words={{ unsaved: words.unsaved, discard: words.discard, save: words.saveAI }}
        onSave={() => void save()}
        onDiscard={() => {
          reset()
          setError('')
        }}
      />
    </div>
  )
}

/** Why a try failed, in words, and what the provider said. */
function Failure({ words, t }: { words: Words; t: Tried }) {
  return (
    <>
      <span className="font-medium">{words.tryWhy(t.why)}</span> <span className="opacity-80">{t.problem}</span>
    </>
  )
}

/** A key: never shown once saved. Typing replaces it; Remove takes it away on Save. */
function KeyRow({
  words,
  id,
  value,
  stored,
  onChange,
}: {
  words: Words
  id: string
  value?: string
  stored: boolean
  onChange: (key?: string) => void
}) {
  return (
    <SettingRow
      label={words.apiKey}
      description={stored && value === '' ? words.keyGoing : undefined}
      htmlFor={id}
      control={
        <div className="flex w-full flex-col items-start gap-1 sm:w-72 sm:items-end">
          <input
            id={id}
            className="ui-input w-full"
            type="password"
            autoComplete="off"
            value={value ?? ''}
            placeholder={stored && value === undefined ? words.keyStored : words.keyPaste}
            onChange={(e) => onChange(e.target.value || undefined)}
          />
          {stored && value === undefined && (
            <Button size="sm" variant="ghost" onClick={() => onChange('')}>
              {words.removeKey}
            </Button>
          )}
        </div>
      }
    />
  )
}

/** Tries the values on screen, saved or not, and says what happened right there. */
function TryRow({
  words,
  disabled,
  trying,
  onTry,
  result,
}: {
  words: Words
  disabled: boolean
  trying: boolean
  onTry: () => void
  result: React.ReactNode
}) {
  return (
    <div className="flex flex-col gap-3 py-4">
      <div className="flex flex-wrap items-center gap-2">
        <Button size="sm" disabled={disabled || trying} onClick={onTry}>
          {trying ? words.trying : words.testAI}
        </Button>
        {disabled && <span className="text-meta text-muted">{words.needModel}</span>}
      </div>
      {result}
    </div>
  )
}
