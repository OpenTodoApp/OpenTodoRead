import { useEffect, useState, type FormEvent, type ReactNode } from 'react'
import { api, Refusal, type Mail, type MailSender } from '../api'
import type { Words } from '../i18n/words'
import { AddressField, Button, Field, Icon, Notice, Problem, Switch, type IconName } from '../ui'
import { SourceAvatar } from './parts'

/** Newsletters from the person's own mailbox (design A, "Chi ti scrive"): connect the mailbox with an app password,
 * then pick, among the senders that send newsletters, those to read in Read. Read only reads the mailbox. */
export function MailSource({
  words,
  demo,
  folders,
  onClose,
  onFollowed,
  mail: given,
}: {
  words: Words
  demo: boolean
  folders: string[]
  onClose: () => void
  /** Newsletters were followed: how many. */
  onFollowed: (n: number) => void
  /** The mailbox as already known (the workbench); else it is asked of the server. */
  mail?: Mail
}) {
  const [mail, setMail] = useState<Mail | null>(given ?? null)
  const [problem, setProblem] = useState('')
  const fail = (err: unknown) => setProblem(mailProblem(words, err))
  useEffect(() => {
    if (given) return
    api.mail().then(setMail, (err: unknown) => setProblem(mailProblem(words, err)))
  }, [words, given])

  if (!mail) return <Problem>{problem}</Problem>
  if (!mail.connected)
    return (
      <MailConnect words={words} demo={demo} onClose={onClose} onConnected={setMail} problem={problem} onFail={fail} />
    )
  return (
    <MailSenders
      words={words}
      mail={mail}
      folders={folders}
      problem={problem}
      onFail={fail}
      onClose={onClose}
      onChanged={setMail}
      onFollowed={onFollowed}
    />
  )
}

/** Says in the person's words why the mailbox could not be used. */
export function mailProblem(words: Words, err: unknown): string {
  if (!(err instanceof Refusal)) return words.offline
  const known: Record<string, string> = {
    mail_sign_in: words.mailSignIn,
    mail_tls: words.mailTls,
    mail_address: words.mailPrivate,
    mail_unreachable: words.mailUnreachable,
    mail_folder: words.mailFolderMissing,
    mail_input: words.mailInput,
  }
  return known[err.code] ?? (err.message || words.offline)
}

function Promise({ icon, children }: { icon: IconName; children: ReactNode }) {
  return (
    <p className="flex items-start gap-2 text-meta text-default">
      <Icon name={icon} size="sm" className="mt-0.5 shrink-0 text-muted" />
      <span>{children}</span>
    </p>
  )
}

export function MailConnect({
  words,
  demo,
  problem,
  onFail,
  onClose,
  onConnected,
}: {
  words: Words
  demo: boolean
  problem: string
  onFail: (err: unknown) => void
  onClose: () => void
  onConnected: (m: Mail) => void
}) {
  const [address, setAddress] = useState('')
  const [host, setHost] = useState('')
  const [changing, setChanging] = useState(false)
  const [password, setPassword] = useState('')
  const [only, setOnly] = useState(false)
  const [busy, setBusy] = useState(false)
  const valid = /^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(address.trim())

  async function guess() {
    if (!valid || changing) return
    try {
      setHost((await api.mailServer(address.trim())).host)
    } catch {
      // The guess is a help only: the server guesses again when connecting.
    }
  }
  async function connect(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    try {
      onConnected(
        await api.connectMail({
          address: address.trim(),
          host: host.trim(),
          password,
          mode: only ? 'folder' : 'senders',
        }),
      )
    } catch (err) {
      onFail(err)
      setBusy(false)
    }
  }
  if (demo)
    return (
      <div className="flex flex-col gap-5">
        <p className="text-body text-default">{words.mailLead}</p>
        <Notice tone="info">{words.mailDemo}</Notice>
      </div>
    )
  return (
    <form className="flex flex-col gap-5" onSubmit={connect}>
      <p className="text-body text-default">{words.mailLead}</p>
      <Field
        label={words.mailAddress}
        type="email"
        autoComplete="email"
        value={address}
        onChange={(e) => {
          setAddress(e.target.value)
          if (!changing) setHost('')
        }}
        onBlur={() => void guess()}
        placeholder="name@example.com"
        required
        autoFocus
      />
      {changing ? (
        <Field
          label={words.mailServerLabel}
          hint={words.mailServerHint}
          value={host}
          onChange={(e) => setHost(e.target.value)}
          placeholder="imap.example.com:993"
        />
      ) : (
        host && (
          <p className="-mt-2 flex flex-wrap items-center gap-x-2 gap-y-1 text-meta text-default">
            <Icon name="check" size="sm" className="text-success" />
            {words.mailServerFound}
            <span className="font-medium text-strong">{host.replace(/:993$/, '')}</span>
            <button
              type="button"
              className="cursor-pointer text-accent hover:underline"
              onClick={() => setChanging(true)}
            >
              {words.change}
            </button>
          </p>
        )
      )}
      <Field
        label={words.mailPassword}
        hint={words.mailPasswordHint}
        type="password"
        autoComplete="off"
        value={password}
        onChange={(e) => setPassword(e.target.value)}
        required
      />
      <Switch checked={only} onChange={setOnly} label={words.mailOnly} description={words.mailOnlyHow} />
      <div className="flex flex-col gap-2 rounded-card bg-sunken p-3">
        <Promise icon="key-round">{words.mailKeepsPassword}</Promise>
        <Promise icon="shield-check">{words.mailOnlyReads}</Promise>
      </div>
      <Problem>{problem}</Problem>
      <div className="flex justify-end gap-2">
        <Button onClick={onClose}>{words.cancel}</Button>
        <Button variant="primary" type="submit" disabled={busy || !valid || !password}>
          {busy ? words.mailConnecting : words.mailConnect}
        </Button>
      </div>
    </form>
  )
}

export function MailSenders({
  words,
  mail,
  folders,
  problem,
  onFail,
  onClose,
  onChanged,
  onFollowed,
}: {
  words: Words
  mail: Mail
  folders: string[]
  problem: string
  onFail: (err: unknown) => void
  onClose: () => void
  onChanged: (m: Mail) => void
  onFollowed: (n: number) => void
}) {
  // New senders first, then those left out before; those already followed close the list.
  const rank = (s: MailSender) => (s.following ? 2 : s.dismissed ? 1 : 0)
  const list = [...mail.senders].sort((a, b) => rank(a) - rank(b) || b.perWeek - a.perWeek)
  // The new senders start chosen, as most people subscribed to them to read them; one tap leaves one out.
  const [picked, setPicked] = useState<string[]>(() =>
    mail.senders.filter((s) => !s.following && !s.dismissed).map((s) => s.address),
  )
  const [folder, setFolder] = useState('Newsletter')
  const [busy, setBusy] = useState(false)
  const toggle = (a: string) => setPicked((p) => (p.includes(a) ? p.filter((x) => x !== a) : [...p, a]))

  async function follow() {
    setBusy(true)
    try {
      // The new senders not picked were shown and left out: they are not proposed again.
      const dismiss = list.filter((s) => !s.following && !s.dismissed && !picked.includes(s.address))
      await api.mailSenders(
        picked,
        dismiss.map((s) => s.address),
        folder.trim(),
      )
      onFollowed(picked.length)
    } catch (err) {
      onFail(err)
      setBusy(false)
    }
  }
  async function change(how: () => Promise<Mail>) {
    setBusy(true)
    try {
      onChanged(await how())
    } catch (err) {
      onFail(err)
    } finally {
      setBusy(false)
    }
  }
  const fresh = list.filter((s) => !s.following).length
  return (
    <div className="flex flex-col gap-5">
      <p className="flex flex-wrap items-center gap-x-2 gap-y-1 text-meta text-muted">
        <Icon name="mail" size="sm" />
        <span className="min-w-0 flex-1 truncate">{words.mailConnectedAs(mail.address ?? '')}</span>
        <Button
          variant="ghost"
          size="sm"
          className="ml-auto"
          disabled={busy}
          onClick={() => void change(api.disconnectMail)}
        >
          {words.mailDisconnect}
        </Button>
      </p>
      {mail.problem && <Problem>{`${words.mailLastRead} ${mail.problem}`}</Problem>}
      {mail.mode !== 'folder' && (
        <section className="flex flex-col gap-2 rounded-card border border-default p-3">
          <h3 className="text-body font-medium text-strong">{words.mailLetters}</h3>
          <p className="text-meta text-default">{mail.letters ? words.mailLettersUse : words.mailLettersHow}</p>
          {mail.letters ? (
            <>
              <AddressField words={words} label={words.mailLetters} url={mail.letters} />
              <div className="flex flex-wrap items-center gap-2">
                <Button
                  variant="ghost"
                  size="sm"
                  disabled={busy}
                  onClick={() => void change(() => api.mailAddress(true))}
                >
                  {words.mailLettersNew}
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  disabled={busy}
                  onClick={() => void change(() => api.mailAddress(false))}
                >
                  {words.mailLettersOff}
                </Button>
              </div>
            </>
          ) : (
            <Button className="self-start" disabled={busy} onClick={() => void change(() => api.mailAddress(true))}>
              {words.mailLettersMake}
            </Button>
          )}
        </section>
      )}
      <p className="text-body text-default">
        {list.length === 0 ? words.mailNoSenders : words.mailSendersLead(list.length)}
      </p>
      {list.length > 0 && (
        <ul className="-mx-2 flex flex-col">
          {list.map((s) => (
            <li key={s.address}>
              <label className="flex min-h-14 cursor-pointer items-center gap-3 rounded-control px-2 py-2 hover:bg-hover has-[:disabled]:cursor-default has-[:disabled]:hover:bg-transparent">
                <input
                  type="checkbox"
                  checked={s.following || picked.includes(s.address)}
                  disabled={s.following}
                  onChange={() => toggle(s.address)}
                  className="size-4 shrink-0 accent-[var(--ot-accent)]"
                />
                <SourceAvatar name={s.name || s.address} />
                <span className="flex min-w-0 flex-1 flex-col">
                  <span className="flex min-w-0 items-baseline gap-2">
                    <span className="truncate text-body font-medium text-strong">{s.name || s.address}</span>
                    <span className="shrink-0 text-meta text-muted">
                      {s.following ? words.mailFollowing : words.mailPerWeek(s.perWeek)}
                    </span>
                  </span>
                  {s.lastSubject && <span className="truncate text-meta text-muted">«{s.lastSubject}»</span>}
                </span>
              </label>
            </li>
          ))}
        </ul>
      )}
      <div className="flex flex-col gap-2 rounded-card bg-sunken p-3">
        <Promise icon="eye">{words.mailHowFound}</Promise>
        <Promise icon="inbox">{mail.mode === 'folder' ? words.mailNewFollowed : words.mailNewOnes}</Promise>
      </div>
      <Problem>{problem}</Problem>
      {fresh > 0 && (
        <>
          <Field label={words.folder} value={folder} onChange={(e) => setFolder(e.target.value)} list="mail-folders" />
          <datalist id="mail-folders">
            {folders.map((f) => (
              <option key={f} value={f} />
            ))}
          </datalist>
          <div className="flex justify-end gap-2">
            <Button onClick={onClose}>{words.cancel}</Button>
            <Button variant="primary" disabled={busy || picked.length === 0} onClick={() => void follow()}>
              {words.mailFollowN(picked.length)}
            </Button>
          </div>
        </>
      )}
    </div>
  )
}
