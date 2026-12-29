import { useCallback, useEffect, useId, useRef, useState, type FormEvent, type ReactNode } from 'react'
import {
  api,
  Refusal,
  type ServiceChoices,
  type ServiceInput,
  type ServiceName,
  type ServiceTried,
  type ServiceView,
  type ServiceWhy,
} from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon, type IconName, Notice, Problem, Select, SettingRow, Switch } from '../ui'
import type { PageProps } from './page'

const icons: Record<ServiceName, IconName> = { notion: 'notebook-pen', folder: 'folder', hook: 'code' }
const notionTokens = 'https://www.notion.so/developers/tokens'

/** Why it failed, in the app's words when it has them. */
function said(words: Words, err: unknown): string {
  if (!(err instanceof Refusal)) return words.offline
  return words.svcWhy[err.code.replace(/^service_/, '') as ServiceWhy] ?? (err.message || words.offline)
}

/** Settings › Other services: where what is kept goes by itself. Each service is a card, closed until it is connected or
 * changed. */
export function Services({ words, onNote, onFail }: PageProps) {
  const [list, setList] = useState<ServiceView[]>([])
  const fail = useRef(onFail)
  const load = useCallback(() => api.services().then((v) => setList(v.services)), [])
  useEffect(() => {
    load().catch((e: unknown) => fail.current(e))
  }, [load])
  // The numbers move by themselves while something is on its way.
  const moving = list.some((s) => s.connected && s.waiting > 0 && !s.why)
  useEffect(() => {
    if (!moving) return
    const t = setInterval(() => void load().catch(() => {}), 4000)
    return () => clearInterval(t)
  }, [moving, load])

  return (
    <div className="space-y-4">
      {list.map((s) => (
        <Service
          key={s.name}
          words={words}
          service={s}
          onChange={(v) => setList((l) => l.map((x) => (x.name === v.name ? v : x)))}
          onNote={onNote}
        />
      ))}
    </div>
  )
}

type CardProps = { words: Words; service: ServiceView; onChange: (s: ServiceView) => void; onNote: (n: string) => void }

export function Service({ words, service: s, onChange, onNote, opened = false }: CardProps & { opened?: boolean }) {
  const [open, setOpen] = useState(opened)
  const id = useId()
  return (
    <section
      aria-labelledby={id}
      className="rounded-card border border-soft bg-surface px-4 max-lg:rounded-phone-card max-lg:border-0"
    >
      <div className="flex items-start gap-3 py-4 sm:gap-4">
        <span
          aria-hidden="true"
          className={`grid size-9 shrink-0 place-items-center rounded-control ${s.connected ? 'bg-accent-soft text-accent' : 'bg-sunken text-muted'}`}
        >
          <Icon name={icons[s.name]} />
        </span>
        <div className="min-w-0 flex-1 basis-0">
          <h2 id={id} className="text-body font-semibold text-strong">
            {words.svcName[s.name]}
          </h2>
          <p className="mt-0.5 text-meta leading-relaxed break-words text-muted">
            {s.connected
              ? [s.account || host(s.address), words.svcSentLine(s.sent, s.waiting)].filter(Boolean).join(' · ')
              : words.svcWhat[s.name]}
          </p>
        </div>
        <Button size="sm" aria-expanded={open} aria-describedby={id} onClick={() => setOpen(!open)}>
          {open ? words.close : s.connected ? words.soundChange : words.svcConnect}
        </Button>
      </div>
      {s.why && (
        <div className="pb-4">
          <Notice tone={s.why === 'busy' || s.why === 'unreachable' ? 'warning' : 'danger'}>
            {words.svcWhy[s.why]}
          </Notice>
        </div>
      )}
      {open && (
        <div className="settings-in divide-y divide-soft border-t border-soft">
          {s.connected ? (
            <Connected
              words={words}
              service={s}
              onChange={onChange}
              onNote={onNote}
              onGone={() => {
                setOpen(false)
                onNote(words.svcDisconnected)
              }}
            />
          ) : (
            <Connect
              words={words}
              name={s.name}
              onConnected={(v) => {
                setOpen(false)
                onChange(v)
                onNote(words.svcConnected)
              }}
            />
          )}
        </div>
      )}
    </section>
  )
}

const host = (address?: string) => (address && URL.canParse(address) ? new URL(address).host : '')

/** What goes: everything or only what is marked, and with its text or not. */
function Choices({
  words,
  value,
  onChange,
}: {
  words: Words
  value: ServiceChoices
  onChange: (c: Partial<ServiceChoices>) => void
}) {
  return (
    <>
      <SwitchRow
        label={words.svcMarked}
        checked={value.what === 'marked'}
        onChange={(on) => onChange({ what: on ? 'marked' : 'all' })}
      />
      <SwitchRow label={words.svcText} checked={value.text} onChange={(text) => onChange({ text })} />
    </>
  )
}

function SwitchRow({ label, ...rest }: { label: string; checked: boolean; onChange: (v: boolean) => void }) {
  return <SettingRow inline label={label} control={<Switch hideLabel label={label} {...rest} />} />
}

function TextRow({
  label,
  line,
  value,
  onChange,
  ...rest
}: {
  label: string
  line?: ReactNode
  value: string
  onChange: (v: string) => void
  type?: 'password' | 'url'
  placeholder?: string
  autoFocus?: boolean
}) {
  const id = useId()
  return (
    <SettingRow
      label={label}
      description={line}
      htmlFor={id}
      control={
        <input
          id={id}
          className="ui-input w-full sm:w-80"
          autoComplete="off"
          spellCheck={false}
          maxLength={2000}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          {...rest}
        />
      }
    />
  )
}

function TokenLine({ words }: { words: Words }) {
  return (
    <>
      {words.svcTokenLine}{' '}
      <a className="text-accent underline" href={notionTokens} target="_blank" rel="noreferrer">
        {words.svcTokenPage}
      </a>
    </>
  )
}

/** Shows the key that signs what an address of one's own receives. */
function KeyRow({ words }: { words: Words }) {
  const [key, setKey] = useState('')
  const id = useId()
  useEffect(() => {
    api.hookKey().then(
      (k) => setKey(k.key),
      () => {},
    )
  }, [])
  return (
    <SettingRow
      label={words.svcKey}
      description={words.svcKeyLine}
      htmlFor={id}
      control={
        <input
          id={id}
          readOnly
          value={key}
          className="ui-input w-full font-mono text-meta sm:w-80"
          onFocus={(e) => e.target.select()}
        />
      }
    />
  )
}

/** Before it is connected: what the service asks, then what goes. Notion first says where the database can go. */
export function Connect({
  words,
  name,
  onConnected,
  start,
}: {
  words: Words
  name: ServiceName
  onConnected: (v: ServiceView) => void
  /** Of Notion: what a try found, to begin from there. */
  start?: ServiceTried
}) {
  const [draft, setDraft] = useState({ address: '', user: '', secret: '' })
  const [tried, setTried] = useState(start)
  const [page, setPage] = useState(start?.pages?.[0]?.id ?? '')
  const [choices, setChoices] = useState<ServiceChoices>({ what: 'all', text: true })
  const [before, setBefore] = useState(true)
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const pageId = useId()
  const set = (change: Partial<typeof draft>) => {
    setDraft((d) => ({ ...d, ...change }))
    setTried(undefined)
    setProblem('')
  }
  const asksPage = name === 'notion' && !tried
  const complete =
    name === 'notion'
      ? draft.secret || tried
      : name === 'folder'
        ? draft.address && draft.user && draft.secret
        : draft.address

  async function go(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setProblem('')
    const input: ServiceInput =
      name === 'notion'
        ? { secret: draft.secret.trim() }
        : name === 'folder'
          ? { address: draft.address.trim(), user: draft.user.trim(), secret: draft.secret }
          : { address: draft.address.trim() }
    try {
      if (asksPage) {
        const t = await api.tryService(name, input)
        if (t.ok) {
          setTried(t)
          setPage(t.pages?.[0]?.id ?? '')
        } else setProblem(t.why ? words.svcWhy[t.why] : (t.problem ?? words.offline))
      } else {
        const lang = document.documentElement.lang || 'en'
        onConnected(await api.connectService(name, { ...input, page, before, choices: { ...choices, lang } }))
      }
    } catch (err) {
      setProblem(said(words, err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className="divide-y divide-soft" onSubmit={(e) => void go(e)}>
      {name === 'notion' && (
        <TextRow
          label={words.svcToken}
          line={<TokenLine words={words} />}
          type="password"
          placeholder="ntn_…"
          value={draft.secret}
          onChange={(secret) => set({ secret })}
        />
      )}
      {tried?.pages && (
        <SettingRow
          label={words.svcPage}
          description={words.svcPageLine(tried.account ?? '')}
          htmlFor={pageId}
          control={
            <Select id={pageId} className="w-full sm:w-80" value={page} onChange={(e) => setPage(e.target.value)}>
              {tried.pages.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.id === 'workspace' ? words.svcPrivate : p.title}
                </option>
              ))}
            </Select>
          }
        />
      )}
      {name !== 'notion' && (
        <TextRow
          label={name === 'folder' ? words.svcFolder : words.svcAddress}
          line={name === 'folder' ? words.svcFolderLine : words.svcAddressLine}
          type="url"
          placeholder={
            name === 'folder'
              ? 'https://cloud.example.com/remote.php/dav/files/ada/Read'
              : 'https://n8n.example.com/webhook/…'
          }
          value={draft.address}
          onChange={(address) => set({ address })}
        />
      )}
      {name === 'folder' && (
        <>
          <TextRow label={words.svcUser} value={draft.user} onChange={(user) => set({ user })} />
          <TextRow
            label={words.svcPassword}
            line={words.svcPasswordLine}
            type="password"
            value={draft.secret}
            onChange={(secret) => set({ secret })}
          />
        </>
      )}
      {name === 'hook' && <KeyRow words={words} />}
      {!asksPage && (
        <>
          <Choices words={words} value={choices} onChange={(c) => setChoices((v) => ({ ...v, ...c }))} />
          <SwitchRow label={words.svcBefore} checked={before} onChange={setBefore} />
        </>
      )}
      <div className="flex flex-col items-end gap-3 py-4">
        {problem && (
          <div className="w-full">
            <Problem>{problem}</Problem>
          </div>
        )}
        <Button type="submit" variant="primary" size="sm" disabled={busy || !complete}>
          {busy ? words.trying : asksPage ? words.svcNext : words.svcConnect}
        </Button>
      </div>
    </form>
  )
}

/** Once connected: what goes, what was not taken, a new token when the old one no longer works, and its actions. */
function Connected({ words, service: s, onChange, onNote, onGone }: CardProps & { onGone: () => void }) {
  const [secret, setSecret] = useState('')
  const [busy, setBusy] = useState(false)
  const [sure, setSure] = useState(false)
  const [problem, setProblem] = useState('')
  const choices = s.choices ?? { what: 'all', text: true }

  async function run(work: () => Promise<void>) {
    setBusy(true)
    setProblem('')
    try {
      await work()
    } catch (err) {
      setProblem(said(words, err))
    } finally {
      setBusy(false)
    }
  }
  const renew = (e: FormEvent) => {
    e.preventDefault()
    void run(async () => {
      onChange(
        await api.connectService(s.name, {
          secret: secret.trim(),
          ...(s.name === 'folder' ? { address: s.address, user: s.account } : {}),
        }),
      )
      setSecret('')
      onNote(words.svcConnected)
    })
  }

  return (
    <>
      {s.why === 'token' && s.name !== 'hook' && (
        <form onSubmit={renew}>
          <TextRow
            label={s.name === 'notion' ? words.svcToken : words.svcPassword}
            line={s.name === 'notion' ? <TokenLine words={words} /> : words.svcPasswordLine}
            type="password"
            value={secret}
            onChange={setSecret}
          />
          <div className="flex justify-end pb-4">
            <Button type="submit" variant="primary" size="sm" disabled={busy || !secret.trim()}>
              {words.svcNewSecret}
            </Button>
          </div>
        </form>
      )}
      <Choices
        words={words}
        value={choices}
        onChange={(c) => {
          onChange({ ...s, choices: { ...choices, ...c } })
          void run(async () => {
            onChange(await api.chooseService(s.name, c))
            onNote(words.svcSaved)
          })
        }}
      />
      {s.name === 'hook' && <KeyRow words={words} />}
      {s.refused.length > 0 && (
        <div className="py-4">
          <h3 className="text-body font-medium text-strong">{words.svcRefused}</h3>
          <ul className="mt-2 space-y-1.5 text-meta">
            {s.refused.map((r) => (
              <li key={r.id} className="min-w-0 break-words">
                <a className="text-default hover:text-accent" href={`/memory?kept=${r.id}`}>
                  {r.title}
                </a>{' '}
                <span className="text-muted">{r.why}</span>
              </li>
            ))}
          </ul>
        </div>
      )}
      <div className="flex flex-col gap-3 py-4">
        <Problem>{problem}</Problem>
        <div className="flex flex-wrap items-center gap-2">
          <Button
            size="sm"
            disabled={busy}
            onClick={() =>
              void run(async () => {
                const v = await api.sendToService(s.name)
                onChange(v)
                if (!v.waiting && !v.why) onNote(words.svcSent)
              })
            }
          >
            <Icon name="upload" size="sm" />
            {words.svcSendNow}
          </Button>
          {s.name === 'notion' && s.address && (
            <a className="ui-btn ui-btn--ghost ui-btn--sm" href={s.address} target="_blank" rel="noreferrer">
              <Icon name="external-link" size="sm" />
              {words.svcOpenNotion}
            </a>
          )}
          <span className="flex-1" />
          <Button
            size="sm"
            variant={sure ? 'danger' : 'ghost'}
            disabled={busy}
            onClick={() =>
              sure
                ? void run(async () => {
                    await api.disconnectService(s.name)
                    onChange({ name: s.name, connected: false, sent: 0, waiting: 0, refused: [] })
                    onGone()
                  })
                : setSure(true)
            }
          >
            {sure ? words.svcDisconnectSure : words.svcDisconnect}
          </Button>
        </div>
      </div>
    </>
  )
}
