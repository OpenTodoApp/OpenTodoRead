import { useEffect, useId, useState, type FormEvent } from 'react'
import { api, type AIConfig, type Provider } from '../api'
import { Button, Select, SettingRow, SettingsSection, Switch } from '../ui'
import type { PageProps } from './page'

const providers: { id: Provider; name: string; model: string }[] = [
  { id: 'anthropic', name: 'Anthropic', model: 'claude-opus-5-5' },
  { id: 'openai', name: 'OpenAI', model: '' },
  { id: 'gemini', name: 'Google Gemini', model: '' },
  { id: 'ollama', name: 'Ollama', model: 'llama3.2' },
  { id: 'compatible', name: 'OpenAI-compatible', model: '' },
]
const off: AIConfig = { provider: '', baseUrl: '', model: '', hasKey: false, ready: false, tag: false, embed: 'words' }

export function AI({ words, me, demo, onNote, onFail }: PageProps) {
  const owner = me.role === 'owner' && !demo
  const [config, setConfig] = useState<AIConfig | null>(null)
  const [provider, setProvider] = useState<Provider>('anthropic')
  const [model, setModel] = useState('')
  const [baseUrl, setBaseUrl] = useState('')
  const [key, setKey] = useState('')
  const [tag, setTag] = useState(false)
  const [embedModel, setEmbedModel] = useState('')
  const [embedUrl, setEmbedUrl] = useState('')
  const [embedKey, setEmbedKey] = useState('')
  const [busy, setBusy] = useState(false)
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
    api.ai().then(
      (c) => {
        setConfig(c)
        if (c.provider) {
          setProvider(c.provider)
          setModel(c.model)
          setBaseUrl(c.baseUrl)
          setTag(c.tag)
          setEmbedModel(c.embed === 'words' ? '' : c.embed)
          setEmbedUrl(c.embedUrl ?? '')
        }
      },
      () => {},
    )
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

  async function save(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    try {
      setConfig(await api.setAI({ provider, baseUrl, model, key, tag, embedModel, embedUrl, embedKey }))
      setKey('')
      setEmbedKey('')
      onNote(words.aiWorks((await api.testAI()).model))
    } catch (err) {
      onFail(err)
    } finally {
      setBusy(false)
    }
  }

  const needsAddress = provider === 'compatible' || provider === 'ollama'
  const keySaved = config?.provider === provider && config.hasKey
  return (
    <form className="space-y-8" onSubmit={save}>
      <SettingsSection title={words.modelSection} description={words.aiBody}>
        <SettingRow
          label={words.provider}
          htmlFor={id.provider}
          control={
            <Select
              id={id.provider}
              value={provider}
              onChange={(e) => {
                const p = e.target.value as Provider
                setProvider(p)
                setModel(p === config?.provider ? config.model : (providers.find((x) => x.id === p)?.model ?? ''))
                setBaseUrl(p === config?.provider ? config.baseUrl : '')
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
              value={model}
              onChange={(e) => setModel(e.target.value)}
              required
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
                value={baseUrl}
                onChange={(e) => setBaseUrl(e.target.value)}
                placeholder={provider === 'ollama' ? 'http://localhost:11434/v1' : 'https://…/v1'}
                inputMode="url"
                required={provider === 'compatible'}
              />
            }
          />
        )}
        {provider !== 'ollama' && (
          <SettingRow
            label={words.apiKey}
            description={keySaved ? words.keySaved : undefined}
            htmlFor={id.key}
            control={
              <input
                id={id.key}
                className="ui-input"
                type="password"
                autoComplete="off"
                value={key}
                onChange={(e) => setKey(e.target.value)}
                required={!keySaved && provider !== 'compatible'}
              />
            }
          />
        )}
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
              value={embedModel}
              onChange={(e) => setEmbedModel(e.target.value)}
              placeholder={
                provider === 'ollama' || provider === 'anthropic' ? 'nomic-embed-text' : 'text-embedding-3-small'
              }
              maxLength={200}
            />
          }
        />
        {embedModel.trim() !== '' && (
          <SettingRow
            label={words.embedUrl}
            description={words.embedUrlHint}
            htmlFor={id.embedUrl}
            control={
              <input
                id={id.embedUrl}
                className="ui-input"
                value={embedUrl}
                onChange={(e) => setEmbedUrl(e.target.value)}
                placeholder="http://localhost:11434/v1"
                inputMode="url"
                required={provider === 'anthropic'}
              />
            }
          />
        )}
        {embedModel.trim() !== '' && embedUrl.trim() !== '' && (
          <SettingRow
            label={words.apiKey}
            description={config?.hasEmbedKey && embedUrl === config.embedUrl ? words.keySaved : undefined}
            htmlFor={id.embedKey}
            control={
              <input
                id={id.embedKey}
                className="ui-input"
                type="password"
                autoComplete="off"
                value={embedKey}
                onChange={(e) => setEmbedKey(e.target.value)}
              />
            }
          />
        )}
      </SettingsSection>
      <SettingsSection title={words.readingSection}>
        <SettingRow
          label={words.tagNew}
          control={<Switch checked={tag} onChange={setTag} label={words.tagNew} hideLabel />}
          inline
        />
      </SettingsSection>
      <div className="flex justify-end gap-2">
        {config?.ready && (
          <Button
            onClick={() =>
              api.deleteAI().then(() => {
                setConfig(off)
                setKey('')
              }, onFail)
            }
          >
            {words.turnOff}
          </Button>
        )}
        <Button variant="primary" type="submit" disabled={busy}>
          {busy ? '…' : `${words.saveAI} · ${words.testAI}`}
        </Button>
      </div>
    </form>
  )
}
