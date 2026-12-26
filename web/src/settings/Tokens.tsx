import { useEffect, useId, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { api, type Token } from '../api'
import type { Words } from '../i18n/words'
import { LINKS } from '../links'
import { Button, copyText, Icon, SettingsSection, type IconName } from '../ui'
import type { PageProps } from './page'

/** What can use this Read. The server knows a token from an RSS app's password; the rest is which steps to show. */
type Kind = keyof Words['connect']
const kinds: { id: Kind; icon: IconName }[] = [
  { id: 'claude', icon: 'message-square' },
  { id: 'claudeCode', icon: 'terminal' },
  { id: 'agent', icon: 'bot' },
  { id: 'otr', icon: 'code' },
  { id: 'app', icon: 'rss' },
  { id: 'script', icon: 'key-round' },
]
const iconOf = (kind: Kind) => kinds.find((k) => k.id === kind)!.icon
type Value = { label: string; value: string }
/** A step: a link to start from, what to do (the words of the other app between **), what to copy, and what to do when the
 * other app looks different. */
type Step = {
  text: string
  link?: { label: string; href: string }
  values?: Value[]
  or?: { title: string; step: Step }
}
/** One way to connect something. A second one has a title, and is closed. */
type Way = { title?: string; steps: Step[] }
type Made = { kind: Kind; token: Token; secret: string }

/** What to do for each kind, with what to copy at each step. The secret is not shown again. */
function waysFor(words: Words, kind: Kind, secret: string, email: string): Way[] {
  const here = location.origin
  const mcp = { label: words.mcpAddress, value: `${here}/mcp` }
  const token = { label: words.tokenValue, value: secret }
  switch (kind) {
    case 'claude': {
      const s = words.claudeSteps
      return [
        {
          steps: [
            { text: s.open, link: { label: s.openLink, href: LINKS.claudeConnectors } },
            { text: s.address, values: [mcp] },
            {
              text: s.token,
              values: [token],
              or: {
                title: s.noKey,
                step: { text: s.otherwise, values: [{ label: 'authorization', value: `Bearer ${secret}` }] },
              },
            },
            { text: s.use },
          ],
        },
      ]
    }
    case 'claudeCode': {
      const s = words.claudeCodeSteps
      return [
        {
          steps: [
            {
              text: s.run,
              values: [
                {
                  label: words.command,
                  value: `claude mcp add --transport http --scope user opentodoread ${here}/mcp --header "Authorization: Bearer ${secret}"`,
                },
              ],
            },
            { text: s.use },
          ],
        },
        {
          title: s.plugin,
          steps: [
            {
              text: s.install,
              values: [
                { label: s.first, value: '/plugin marketplace add OpenTodoApp/OpenTodoRead' },
                { label: s.second, value: '/plugin install opentodo-read@opentodo-read' },
              ],
            },
            { text: s.answer, values: [{ label: words.mcpAddress, value: here }, token] },
          ],
        },
      ]
    }
    case 'agent':
      return [{ steps: [{ text: words.connectSteps.agent, values: [mcp, token] }] }]
    case 'otr':
      return [
        {
          steps: [
            { text: words.connectSteps.otr, values: [{ label: words.command, value: `otr login ${here} ${secret}` }] },
          ],
        },
      ]
    case 'app':
      return [
        {
          steps: [
            {
              text: words.connectSteps.app,
              values: [
                { label: words.rssAppAddress, value: `${here}/api/greader.php` },
                { label: words.rssAppUser, value: email },
                { label: words.rssAppPassword, value: secret },
              ],
            },
          ],
        },
      ]
    case 'script':
      return [
        {
          steps: [
            {
              text: words.connectSteps.script,
              values: [
                token,
                { label: words.command, value: `curl -H "Authorization: Bearer ${secret}" ${here}/api/v1/today` },
              ],
            },
          ],
        },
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
      setMade({ kind, token, secret })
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
          <Steps words={words} made={made} email={me.email} onDone={() => setMade(null)} />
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
      <p className="w-full text-meta text-muted">
        {kind === 'claude' && `${words.claudeSteps.before} `}
        {words.connectNext}
      </p>
    </form>
  )
}

/** What to do with what was just made: numbered when there is more than one step, each value with its own copy button. */
function Steps({ words, made, email, onDone }: { words: Words; made: Made; email: string; onDone: () => void }) {
  const [copied, setCopied] = useState<{ value: string; ok: boolean } | null>(null)
  const ways = waysFor(words, made.kind, made.secret, email)
  const body = (step: Step): ReactNode => (
    <>
      <p className="text-meta text-default">
        {step.link && (
          <a
            href={step.link.href}
            target="_blank"
            rel="noreferrer"
            className="me-1 font-medium text-accent underline underline-offset-2"
          >
            {step.link.label}
          </a>
        )}
        {step.text.split('**').map((part, i) =>
          i % 2 ? (
            <b key={i} className="font-semibold text-strong">
              {part}
            </b>
          ) : (
            part
          ),
        )}
      </p>
      {step.values && (
        <dl className="mt-2 space-y-3">
          {step.values.map((v) => (
            <Copyable
              key={v.label}
              words={words}
              {...v}
              alone={step.values!.length === 1}
              done={copied?.ok === true && copied.value === v.value}
              onCopy={() => void copyText(v.value).then((ok) => setCopied({ value: v.value, ok }))}
            />
          ))}
        </dl>
      )}
      {step.or && (
        <More title={step.or.title} className="mt-1">
          {body(step.or.step)}
        </More>
      )}
    </>
  )
  const list = (steps: Step[]) =>
    steps.length === 1 ? (
      body(steps[0])
    ) : (
      <ol className="space-y-4">
        {steps.map((step, n) => (
          <li key={n} className="flex gap-3">
            <span aria-hidden className="w-4 shrink-0 text-end text-meta font-semibold text-muted tabular-nums">
              {n + 1}
            </span>
            <div className="min-w-0 flex-1">{body(step)}</div>
          </li>
        ))}
      </ol>
    )
  return (
    <div
      className="settings-in mt-3 rounded-card border border-accent bg-surface p-4 max-lg:rounded-phone-card"
      data-holds-notice
    >
      <div className="flex items-center gap-3">
        <Tile icon={iconOf(made.kind)} />
        <p className="min-w-0 flex-1 text-body font-semibold text-strong">{made.token.name}</p>
      </div>
      <div className="mt-4">{list(ways[0].steps)}</div>
      {ways.slice(1).map((way) => (
        <More key={way.title} title={way.title!} className="mt-4 border-t border-soft pt-2">
          {list(way.steps)}
        </More>
      ))}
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

/** Another way, closed until asked for. */
function More({ title, className, children }: { title: string; className: string; children: ReactNode }) {
  return (
    <details className={`group ${className}`}>
      <summary className="flex min-h-11 cursor-pointer list-none items-center gap-1 text-meta font-medium text-default hover:text-strong [&::-webkit-details-marker]:hidden">
        {title}
        <Icon
          name="chevron-right"
          size="xs"
          className="text-muted transition-transform group-open:rotate-90 motion-reduce:transition-none"
        />
      </summary>
      <div className="pt-1 pb-2">{children}</div>
    </details>
  )
}

/** A value and its copy button. One alone in its step is named by the step, so its label is only for screen readers. */
function Copyable({
  words,
  label,
  value,
  alone,
  done,
  onCopy,
}: Value & { words: Words; alone: boolean; done: boolean; onCopy: () => void }) {
  return (
    <div>
      <dt className={alone ? 'sr-only' : 'mb-1 text-meta font-medium text-default'}>{label}</dt>
      <dd className="flex items-center gap-1 rounded-control bg-sunken py-1 ps-3 pe-1">
        <input
          readOnly
          value={value}
          aria-label={label}
          className="min-w-0 flex-1 bg-transparent font-mono text-meta text-default outline-none"
          onFocus={(e) => e.target.select()}
        />
        <Button size="sm" variant="ghost" className="ui-btn--icon" aria-label={words.copyOf(label)} onClick={onCopy}>
          <Icon name={done ? 'check' : 'copy'} className={done ? 'text-success' : ''} />
        </Button>
      </dd>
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
