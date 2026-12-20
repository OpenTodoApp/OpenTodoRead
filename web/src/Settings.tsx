import { useEffect, useState, type FormEvent } from 'react'
import {
  api,
  Refusal,
  type AIConfig,
  type Person,
  type Provider,
  type Rule,
  type RuleAction,
  type RuleField,
  type Source,
  type Token,
} from './api'
import type { Words } from './i18n/words'
import { Dialog } from './reader/Dialog'
import { Button, Field, Problem } from './ui'

export function Settings({
  words,
  me,
  demo,
  sources,
  ai,
  onClose,
  onOut,
}: {
  words: Words
  me: Person
  demo: boolean
  sources: Source[]
  ai: boolean
  onClose: () => void
  onOut: () => void
}) {
  const [people, setPeople] = useState<Person[]>([])
  const [link, setLink] = useState('')
  const [note, setNote] = useState('')
  const [problem, setProblem] = useState('')
  const [old, setOld] = useState('')
  const [fresh, setFresh] = useState('')
  const owner = me.role === 'owner'

  useEffect(() => {
    if (owner)
      api.people().then(
        (r) => setPeople(r.people),
        () => {},
      )
  }, [owner])

  function fail(e: unknown) {
    setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
  }

  async function importFile(file: File) {
    setProblem('')
    try {
      const r = await api.importOPML(await file.text())
      setNote(words.imported(r.added))
    } catch (e) {
      fail(e)
    }
  }

  async function changePassword(e: FormEvent) {
    e.preventDefault()
    setProblem('')
    try {
      await api.password(old, fresh)
      setOld('')
      setFresh('')
      setNote(words.passwordChanged)
    } catch (err) {
      fail(err)
    }
  }

  return (
    <Dialog title={words.settings} words={words} onClose={onClose}>
      <Problem>{problem}</Problem>
      {note && (
        <p role="status" className="rounded-control bg-success-soft px-3 py-2 text-sm text-on-success-soft">
          {note}
        </p>
      )}

      <section className="flex flex-col gap-2">
        <h3 className="font-semibold">{words.you}</h3>
        <p className="text-muted">
          {me.name}
          {!me.demo && ` · ${me.email}`}
        </p>
        <div>
          <Button onClick={() => api.signOut().finally(onOut)}>{words.signOut}</Button>
        </div>
      </section>

      <section className="flex flex-col gap-2 border-t border-default pt-4">
        <h3 className="font-semibold">{words.importExport}</h3>
        {!demo && <p className="text-sm text-muted">{words.importBody}</p>}
        <div className="flex flex-wrap gap-2">
          {!demo && (
            <label className="cursor-pointer rounded-control bg-sunken px-3 py-1.5 hover:bg-hover">
              {words.importFile}
              <input
                type="file"
                accept=".opml,.xml,text/xml,text/x-opml"
                className="sr-only"
                onChange={(e) => e.target.files?.[0] && void importFile(e.target.files[0])}
              />
            </label>
          )}
          <a href="/api/v1/opml" download className="rounded-control bg-sunken px-3 py-1.5 hover:bg-hover">
            {words.exportFile}
          </a>
        </div>
      </section>

      <AI words={words} owner={owner && !demo} onNote={setNote} onFail={fail} />

      <Rules words={words} sources={sources} ai={ai} onNote={setNote} onFail={fail} />

      {!demo && <Tokens words={words} onFail={fail} />}

      {owner && !demo && (
        <section className="flex flex-col gap-2 border-t border-default pt-4">
          <h3 className="font-semibold">{words.people}</h3>
          <p className="text-sm text-muted">{words.peopleBody}</p>
          <ul className="flex flex-col gap-1">
            {people.map((p) => (
              <li key={p.id} className="flex items-center justify-between gap-2">
                <span>
                  {p.name} <span className="text-sm text-muted">{p.email}</span>
                </span>
                {p.role === 'owner' ? (
                  <span className="text-sm text-muted">{words.owner}</span>
                ) : (
                  <Button
                    variant="link"
                    onClick={() =>
                      api.removePerson(p.id).then(() => setPeople((list) => list.filter((x) => x.id !== p.id)), fail)
                    }
                  >
                    {words.remove}
                  </Button>
                )}
              </li>
            ))}
          </ul>
          <div>
            <Button onClick={() => api.invite().then((r) => setLink(r.link), fail)}>{words.invite}</Button>
          </div>
          {link && (
            <p className="text-sm">
              {words.copied}{' '}
              <input
                readOnly
                value={link}
                className="mt-1 w-full rounded-control bg-sunken px-2 py-1 font-mono text-xs"
                onFocus={(e) => e.target.select()}
              />
            </p>
          )}
        </section>
      )}

      {!demo && (
        <form className="flex flex-col gap-3 border-t border-default pt-4" onSubmit={changePassword}>
          <h3 className="font-semibold">{words.changePassword}</h3>
          <Field
            label={words.oldPassword}
            type="password"
            value={old}
            onChange={(e) => setOld(e.target.value)}
            autoComplete="current-password"
            required
          />
          <Field
            label={words.newPassword}
            type="password"
            hint={words.passwordHint}
            value={fresh}
            onChange={(e) => setFresh(e.target.value)}
            autoComplete="new-password"
            minLength={10}
            required
          />
          <div>
            <Button type="submit">{words.changePassword}</Button>
          </div>
        </form>
      )}
    </Dialog>
  )
}

function Rules({
  words,
  sources,
  ai,
  onNote,
  onFail,
}: {
  words: Words
  sources: Source[]
  ai: boolean
  onNote: (s: string) => void
  onFail: (e: unknown) => void
}) {
  const [rules, setRules] = useState<Rule[]>([])
  const [text, setText] = useState('')
  const [field, setField] = useState<RuleField>('title')
  const [sourceId, setSourceId] = useState('')
  const [action, setAction] = useState<RuleAction>('read')
  const [label, setLabel] = useState('')
  const [sentence, setSentence] = useState('')
  const [drafting, setDrafting] = useState(false)

  async function draft(e: FormEvent) {
    e.preventDefault()
    setDrafting(true)
    try {
      const r = (await api.draftRule(sentence)).rule
      setText(r.words.join(', '))
      setField(r.field)
      setSourceId(r.sourceId)
      setAction(r.action)
      setLabel(r.label ?? '')
      onNote(words.drafted)
    } catch (err) {
      onFail(err)
    } finally {
      setDrafting(false)
    }
  }

  useEffect(() => {
    api.rules().then(
      (r) => setRules(r.rules),
      () => {},
    )
  }, [])

  const fields: Record<RuleField, string> = {
    title: words.fieldTitle,
    text: words.fieldText,
    author: words.fieldAuthor,
    any: words.fieldAny,
  }
  const actions: Record<RuleAction, string> = {
    read: words.actionRead,
    save: words.actionSave,
    label: words.actionLabel,
  }
  const sourceName = (id: string) => (id ? (sources.find((s) => s.id === id)?.name ?? '') : words.anySource)

  async function add(e: FormEvent) {
    e.preventDefault()
    const list = text
      .split(',')
      .map((w) => w.trim())
      .filter(Boolean)
    try {
      const r = await api.addRule({
        sourceId,
        field,
        words: list,
        action,
        label: action === 'label' ? label : undefined,
      })
      setRules((all) => [...all, { ...r.rule, hits: r.applied }])
      setText('')
      setLabel('')
      onNote(words.applied(r.applied))
    } catch (err) {
      onFail(err)
    }
  }

  const select = 'rounded-control bg-sunken px-2 py-1.5'
  return (
    <section className="flex flex-col gap-3 border-t border-default pt-4">
      <h3 className="font-semibold">{words.rules}</h3>
      <p className="text-sm text-muted">{words.rulesBody}</p>
      {rules.length === 0 ? (
        <p className="text-sm text-muted">{words.noRules}</p>
      ) : (
        <ul className="flex flex-col gap-1">
          {rules.map((r) => (
            <li key={r.id} className="flex items-center justify-between gap-2">
              <span className="min-w-0">
                <span className="font-medium">{r.words.join(', ')}</span>{' '}
                <span className="text-sm text-muted">
                  · {fields[r.field]} · {sourceName(r.sourceId)} → {actions[r.action]}
                  {r.label ? ` “${r.label}”` : ''} · {words.hits(r.hits)}
                </span>
              </span>
              <Button
                variant="link"
                onClick={() =>
                  api.deleteRule(r.id).then(() => setRules((all) => all.filter((x) => x.id !== r.id)), onFail)
                }
              >
                {words.remove}
              </Button>
            </li>
          ))}
        </ul>
      )}
      {ai && (
        <form className="flex flex-col gap-2" onSubmit={draft}>
          <div>
            <Field
              label={words.ruleSentence}
              hint={words.ruleSentenceHint}
              value={sentence}
              onChange={(e) => setSentence(e.target.value)}
              maxLength={500}
              required
            />
          </div>
          <div>
            <Button type="submit" disabled={drafting}>
              {drafting ? '…' : words.draft}
            </Button>
          </div>
        </form>
      )}
      <form className="flex flex-col gap-3" onSubmit={add}>
        <Field
          label={words.ruleWords}
          hint={words.ruleWordsHint}
          value={text}
          onChange={(e) => setText(e.target.value)}
          required
        />
        <div className="flex flex-wrap items-center gap-2 text-sm">
          <label className="flex items-center gap-1.5">
            {words.ruleIn}
            <select className={select} value={field} onChange={(e) => setField(e.target.value as RuleField)}>
              {(Object.keys(fields) as RuleField[]).map((f) => (
                <option key={f} value={f}>
                  {fields[f]}
                </option>
              ))}
            </select>
          </label>
          <label className="flex items-center gap-1.5">
            {words.ruleFrom}
            <select className={`${select} max-w-48`} value={sourceId} onChange={(e) => setSourceId(e.target.value)}>
              <option value="">{words.anySource}</option>
              {sources.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name}
                </option>
              ))}
            </select>
          </label>
          <label className="flex items-center gap-1.5">
            {words.ruleDo}
            <select className={select} value={action} onChange={(e) => setAction(e.target.value as RuleAction)}>
              {(Object.keys(actions) as RuleAction[]).map((a) => (
                <option key={a} value={a}>
                  {actions[a]}
                </option>
              ))}
            </select>
          </label>
          {action === 'label' && (
            <input
              aria-label={words.newLabel}
              placeholder={words.newLabel}
              value={label}
              onChange={(e) => setLabel(e.target.value)}
              maxLength={40}
              required
              className={`${select} w-36`}
            />
          )}
        </div>
        <div>
          <Button type="submit">{words.addRule}</Button>
        </div>
      </form>
    </section>
  )
}

const providers: { id: Provider; name: string; model: string }[] = [
  { id: 'anthropic', name: 'Anthropic', model: 'claude-opus-5-5' },
  { id: 'openai', name: 'OpenAI', model: '' },
  { id: 'gemini', name: 'Google Gemini', model: '' },
  { id: 'ollama', name: 'Ollama', model: 'llama3.2' },
  { id: 'compatible', name: 'OpenAI-compatible', model: '' },
]

function AI({
  words,
  owner,
  onNote,
  onFail,
}: {
  words: Words
  owner: boolean
  onNote: (s: string) => void
  onFail: (e: unknown) => void
}) {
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
      <section className="flex flex-col gap-2 border-t border-default pt-4">
        <h3 className="font-semibold">{words.ai}</h3>
        <p className="text-sm text-muted">
          {config?.provider === 'demo'
            ? words.aiDemo
            : config?.ready
              ? words.aiMember(name(config.provider), config.model)
              : words.aiNone}
        </p>
      </section>
    )

  async function save(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    try {
      setConfig(await api.setAI({ provider, baseUrl, model, key, tag, embedModel, embedUrl, embedKey }))
      setKey('')
      setEmbedKey('')
      const r = await api.testAI()
      onNote(words.aiWorks(r.model))
    } catch (err) {
      onFail(err)
    } finally {
      setBusy(false)
    }
  }

  const needsAddress = provider === 'compatible' || provider === 'ollama'
  const sameProvider = config?.provider === provider
  return (
    <form className="flex flex-col gap-3 border-t border-default pt-4" onSubmit={save}>
      <h3 className="font-semibold">{words.ai}</h3>
      <p className="text-sm text-muted">{words.aiBody}</p>
      <label className="flex flex-col gap-1">
        <span className="text-sm font-medium">{words.provider}</span>
        <select
          className="rounded-control bg-sunken px-2 py-2"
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
        </select>
      </label>
      <Field label={words.model} value={model} onChange={(e) => setModel(e.target.value)} required maxLength={200} />
      {needsAddress && (
        <Field
          label={words.baseUrl}
          hint={words.baseUrlHint}
          value={baseUrl}
          onChange={(e) => setBaseUrl(e.target.value)}
          placeholder={provider === 'ollama' ? 'http://localhost:11434/v1' : 'https://…/v1'}
          inputMode="url"
          required={provider === 'compatible'}
        />
      )}
      {provider !== 'ollama' && (
        <Field
          label={words.apiKey}
          hint={sameProvider && config?.hasKey ? words.keySaved : undefined}
          type="password"
          autoComplete="off"
          value={key}
          onChange={(e) => setKey(e.target.value)}
          required={!(sameProvider && config?.hasKey) && provider !== 'compatible'}
        />
      )}
      <Field
        label={words.embedModel}
        hint={words.embedHint}
        value={embedModel}
        onChange={(e) => setEmbedModel(e.target.value)}
        placeholder={provider === 'ollama' || provider === 'anthropic' ? 'nomic-embed-text' : 'text-embedding-3-small'}
        maxLength={200}
      />
      {embedModel.trim() !== '' && (
        <>
          <Field
            label={words.embedUrl}
            hint={words.embedUrlHint}
            value={embedUrl}
            onChange={(e) => setEmbedUrl(e.target.value)}
            placeholder="http://localhost:11434/v1"
            inputMode="url"
            required={provider === 'anthropic'}
          />
          {embedUrl.trim() !== '' && (
            <Field
              label={words.apiKey}
              hint={config?.hasEmbedKey && embedUrl === config.embedUrl ? words.keySaved : undefined}
              type="password"
              autoComplete="off"
              value={embedKey}
              onChange={(e) => setEmbedKey(e.target.value)}
            />
          )}
        </>
      )}
      <label className="flex items-start gap-2 text-sm">
        <input type="checkbox" className="mt-0.5" checked={tag} onChange={(e) => setTag(e.target.checked)} />
        <span>{words.tagNew}</span>
      </label>
      <div className="flex gap-2">
        <Button variant="primary" type="submit" disabled={busy}>
          {busy ? '…' : `${words.saveAI} · ${words.testAI}`}
        </Button>
        {config?.ready && (
          <Button
            onClick={() =>
              api.deleteAI().then(() => {
                setConfig({
                  provider: '',
                  baseUrl: '',
                  model: '',
                  hasKey: false,
                  ready: false,
                  tag: false,
                  embed: 'words',
                })
                setKey('')
              }, onFail)
            }
          >
            {words.turnOff}
          </Button>
        )}
      </div>
    </form>
  )
}

function Tokens({ words, onFail }: { words: Words; onFail: (e: unknown) => void }) {
  const [tokens, setTokens] = useState<Token[]>([])
  const [name, setName] = useState('')
  const [made, setMade] = useState<{ name: string; secret: string } | null>(null)
  const lang = document.documentElement.lang || 'en'
  const here = location.origin

  useEffect(() => {
    api.tokens().then(
      (r) => setTokens(r.tokens),
      () => {},
    )
  }, [])

  async function make(e: FormEvent) {
    e.preventDefault()
    try {
      const r = await api.addToken(name)
      setTokens((list) => [r.token, ...list])
      setMade({ name: r.token.name, secret: r.secret })
      setName('')
    } catch (err) {
      onFail(err)
    }
  }

  const day = (iso: string) => new Date(iso).toLocaleDateString(lang, { day: 'numeric', month: 'short' })
  const copyable = 'w-full rounded-control bg-sunken px-2 py-1 font-mono text-xs'
  return (
    <section className="flex flex-col gap-3 border-t border-default pt-4">
      <h3 className="font-semibold">{words.tokens}</h3>
      <p className="text-sm text-muted">{words.tokensBody}</p>
      {tokens.length > 0 && (
        <ul className="flex flex-col gap-1">
          {tokens.map((t) => (
            <li key={t.id} className="flex items-center justify-between gap-2">
              <span>
                {t.name}{' '}
                <span className="text-sm text-muted">· {t.used ? words.lastUsed(day(t.used)) : words.neverUsed}</span>
              </span>
              <Button
                variant="link"
                onClick={() =>
                  api.deleteToken(t.id).then(() => setTokens((list) => list.filter((x) => x.id !== t.id)), onFail)
                }
              >
                {words.remove}
              </Button>
            </li>
          ))}
        </ul>
      )}
      {made && (
        <div className="flex flex-col gap-1 rounded-control bg-success-soft px-3 py-2 text-sm text-on-success-soft">
          <p className="font-medium">{words.tokenOnce}</p>
          <input
            readOnly
            value={made.secret}
            aria-label={made.name}
            className={copyable}
            onFocus={(e) => e.target.select()}
          />
          <p className="mt-1">{words.cliHint}</p>
          <input
            readOnly
            value={`otr login ${here} ${made.secret}`}
            aria-label={words.cliHint}
            className={copyable}
            onFocus={(e) => e.target.select()}
          />
          <p className="mt-1">{words.mcpHint}</p>
          <input
            readOnly
            value={`claude mcp add --transport http opentodoread ${here}/mcp --header "Authorization: Bearer ${made.secret}"`}
            aria-label={words.mcpHint}
            className={copyable}
            onFocus={(e) => e.target.select()}
          />
        </div>
      )}
      <form className="flex flex-col gap-2" onSubmit={make}>
        <Field
          label={words.tokenName}
          hint={words.tokenNameHint}
          value={name}
          onChange={(e) => setName(e.target.value)}
          maxLength={60}
          required
        />
        <div>
          <Button type="submit">{words.makeToken}</Button>
        </div>
      </form>
    </section>
  )
}
