import { useEffect, useId, useRef, useState, type FormEvent } from 'react'
import { api, type Token } from '../api'
import type { Words } from '../i18n/words'
import { Button, copyText, Icon, SettingsSection, type IconName } from '../ui'
import type { PageProps } from './page'

/** What can use this Read. The server knows a token from an RSS app's password; the rest is which steps to show. */
type Kind = 'agent' | 'otr' | 'app' | 'script'
const kinds: { id: Kind; icon: IconName }[] = [
  { id: 'agent', icon: 'bot' },
  { id: 'otr', icon: 'code' },
  { id: 'app', icon: 'rss' },
  { id: 'script', icon: 'key-round' },
]
const iconOf = (kind: Kind) => kinds.find((k) => k.id === kind)!.icon
type Made = { kind: Kind; token: Token; values: { label: string; value: string }[] }

/** What to copy into each kind, once: the secret is not shown again. */
function valuesFor(words: Words, kind: Kind, secret: string, email: string): Made['values'] {
  const here = location.origin
  switch (kind) {
    case 'agent':
      return [
        {
          label: words.command,
          value: `claude mcp add --transport http opentodoread ${here}/mcp --header "Authorization: Bearer ${secret}"`,
        },
        { label: words.mcpAddress, value: `${here}/mcp` },
        { label: words.tokenValue, value: secret },
      ]
    case 'otr':
      return [{ label: words.command, value: `otr login ${here} ${secret}` }]
    case 'app':
      return [
        { label: words.rssAppAddress, value: `${here}/api/greader.php` },
        { label: words.rssAppUser, value: email },
        { label: words.rssAppPassword, value: secret },
      ]
    case 'script':
      return [
        { label: words.tokenValue, value: secret },
        { label: words.command, value: `curl -H "Authorization: Bearer ${secret}" ${here}/api/v1/today` },
      ]
  }
}

/** Settings › Tokens: choose what to connect, name it, and copy what it needs; then what is connected already. */
export function Tokens({ words, me, onFail }: PageProps) {
  const [tokens, setTokens] = useState<Token[] | null>(null)
  const [kind, setKind] = useState<Kind | null>(null)
  const [made, setMade] = useState<Made | null>(null)

  useEffect(() => {
    api.tokens().then(
      (r) => setTokens(r.tokens),
      () => {},
    )
  }, [])

  async function make(kind: Kind, name: string) {
    try {
      const { token, secret } = await api.addToken(name, kind === 'app')
      setTokens((list) => [token, ...(list ?? [])])
      setMade({ kind, token, values: valuesFor(words, kind, secret, me.email) })
      setKind(null)
    } catch (err) {
      onFail(err)
    }
  }

  return (
    <>
      <section aria-labelledby="connect">
        <h2
          id="connect"
          className="px-0.5 text-body font-semibold text-strong max-lg:px-1 max-lg:text-meta max-lg:text-muted"
        >
          {words.connectTitle}
        </h2>
        {made ? (
          <Steps words={words} made={made} onDone={() => setMade(null)} />
        ) : kind ? (
          <Name
            words={words}
            kind={kind}
            taken={(tokens ?? []).map((t) => t.name)}
            onMake={(name) => make(kind, name)}
            onBack={() => setKind(null)}
          />
        ) : (
          <div className="mt-3 grid gap-3 sm:grid-cols-2">
            {kinds.map((k) => (
              <button
                key={k.id}
                type="button"
                onClick={() => setKind(k.id)}
                className="flex cursor-pointer items-center gap-3 rounded-card border border-soft bg-surface p-4 text-start transition-colors hover:border-strong max-lg:rounded-phone-card max-lg:border-0"
              >
                <Tile icon={k.icon} />
                <What words={words} kind={k.id} />
              </button>
            ))}
          </div>
        )}
      </section>

      <SettingsSection title={words.connected}>
        {tokens?.length === 0 && <p className="py-4 text-meta text-muted">{words.noTokens}</p>}
        {tokens?.map((t) => (
          <Connected
            key={t.id}
            words={words}
            token={t}
            onRemove={() =>
              api.deleteToken(t.id).then(() => {
                setTokens((list) => (list ?? []).filter((x) => x.id !== t.id))
                setMade((m) => (m?.token.id === t.id ? null : m))
              }, onFail)
            }
          />
        ))}
      </SettingsSection>
    </>
  )
}

function Tile({ icon }: { icon: IconName }) {
  return (
    <span className="flex size-9 shrink-0 items-center justify-center rounded-control bg-accent-soft text-on-accent-soft">
      <Icon name={icon} size="md" />
    </span>
  )
}

function What({ words, kind }: { words: Words; kind: Kind }) {
  return (
    <span className="min-w-0">
      <span className="block text-body font-medium text-strong">{words.connect[kind].name}</span>
      <span className="mt-0.5 block text-meta text-muted">{words.connect[kind].line}</span>
    </span>
  )
}

/** The one chosen, and what to call it: a name not taken yet is proposed, so two can be told apart. */
function Name({
  words,
  kind,
  taken,
  onMake,
  onBack,
}: {
  words: Words
  kind: Kind
  taken: string[]
  onMake: (name: string) => Promise<void>
  onBack: () => void
}) {
  const [name, setName] = useState(() => {
    const { example } = words.connect[kind]
    let n = 1
    while (taken.includes(n > 1 ? `${example} ${n}` : example)) n++
    return n > 1 ? `${example} ${n}` : example
  })
  const [busy, setBusy] = useState(false)
  const id = useId()
  const field = useRef<HTMLInputElement>(null)
  useEffect(() => field.current?.select(), [])
  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    await onMake(name)
    setBusy(false)
  }
  return (
    <form
      onSubmit={submit}
      className="settings-in mt-3 flex flex-wrap items-end gap-x-3 gap-y-4 rounded-card border border-accent bg-surface p-4 max-lg:rounded-phone-card"
    >
      <div className="flex w-full items-center gap-3">
        <Tile icon={iconOf(kind)} />
        <What words={words} kind={kind} />
      </div>
      <div className="min-w-0 flex-1 basis-56">
        <label htmlFor={id} className="mb-1.5 block text-meta font-medium text-default">
          {words.connectName}
        </label>
        <input
          ref={field}
          id={id}
          className="ui-input w-full"
          value={name}
          onChange={(e) => setName(e.target.value)}
          maxLength={60}
          required
        />
      </div>
      <Button type="submit" variant="primary" disabled={busy || !name.trim()}>
        {kind === 'app' ? words.makePassword : words.makeToken}
      </Button>
      <Button variant="ghost" onClick={onBack}>
        {words.cancel}
      </Button>
    </form>
  )
}

/** What to do with what was just made, each value with its own copy button. */
function Steps({ words, made, onDone }: { words: Words; made: Made; onDone: () => void }) {
  const [copied, setCopied] = useState<{ label: string; ok: boolean } | null>(null)
  return (
    <div
      className="settings-in mt-3 rounded-card border border-accent bg-surface p-4 max-lg:rounded-phone-card"
      data-holds-notice
    >
      <div className="flex items-start gap-3">
        <Tile icon={iconOf(made.kind)} />
        <div className="min-w-0 flex-1">
          <p className="text-body font-semibold text-strong">{made.token.name}</p>
          <p className="mt-0.5 text-meta text-muted">{words.connectSteps[made.kind]}</p>
        </div>
      </div>
      <dl className="mt-4 space-y-3">
        {made.values.map((v) => {
          const done = copied?.label === v.label && copied.ok
          return (
            <div key={v.label}>
              <dt className="mb-1 text-meta font-medium text-default">{v.label}</dt>
              <dd className="flex items-center gap-1 rounded-control bg-sunken py-1 ps-3 pe-1">
                <input
                  readOnly
                  value={v.value}
                  aria-label={v.label}
                  className="min-w-0 flex-1 bg-transparent font-mono text-meta text-default outline-none"
                  onFocus={(e) => e.target.select()}
                />
                <Button
                  size="sm"
                  variant="ghost"
                  className="ui-btn--icon"
                  aria-label={words.copyOf(v.label)}
                  onClick={() => void copyText(v.value).then((ok) => setCopied({ label: v.label, ok }))}
                >
                  <Icon name={done ? 'check' : 'copy'} className={done ? 'text-success' : ''} />
                </Button>
              </dd>
            </div>
          )
        })}
      </dl>
      <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
        <p role="status" className="text-meta text-muted">
          {copied ? (copied.ok ? words.copied : words.copyFailed) : words.tokenOnce}
        </p>
        <Button size="sm" onClick={onDone}>
          {words.done}
        </Button>
      </div>
    </div>
  )
}

/** Something connected: what it is, when it last came, and removing it, which asks once more: it stops at once. */
function Connected({ words, token: t, onRemove }: { words: Words; token: Token; onRemove: () => void }) {
  const [sure, setSure] = useState(false)
  const lang = document.documentElement.lang || 'en'
  const day = (iso: string) => new Date(iso).toLocaleDateString(lang, { day: 'numeric', month: 'short' })
  return (
    <div className="flex items-center gap-3 py-3">
      <span className="text-muted">
        <Icon name={t.app ? 'rss' : 'key-round'} />
      </span>
      <div className="min-w-0 flex-1">
        <p className="truncate text-body font-medium text-strong">{t.name}</p>
        <p className="text-meta text-muted">
          {[t.app && words.rssApp, words.added(day(t.created)), t.used ? words.lastUsed(day(t.used)) : words.neverUsed]
            .filter(Boolean)
            .join(' · ')}
        </p>
      </div>
      <Button
        size="sm"
        variant={sure ? 'danger' : 'ghost'}
        onBlur={() => setSure(false)}
        onClick={() => (sure ? onRemove() : setSure(true))}
      >
        {sure ? words.removeSure : words.remove}
      </Button>
    </div>
  )
}
