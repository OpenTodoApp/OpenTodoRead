import { useEffect, useState, type FormEvent } from 'react'
import { api, Refusal, type Person, type Status } from './api'
import type { Words } from './i18n/words'
import { Button, Field, Logo, Problem } from './ui'

function message(e: unknown, words: Words): string {
  if (e instanceof Refusal) return e.code === 'offline' ? words.offline : e.message
  return words.offline
}

function Frame({
  words,
  title,
  body,
  children,
}: {
  words: Words
  title: string
  body?: string
  children: React.ReactNode
}) {
  return (
    <main className="mx-auto flex min-h-dvh w-full max-w-md flex-col justify-center gap-6 px-5 py-10">
      <div className="flex items-center gap-3">
        <Logo size={36} />
        <span className="text-xl font-semibold tracking-tight">{words.name}</span>
      </div>
      <p className="font-serif text-2xl leading-snug">{words.lead}</p>
      <section className="flex flex-col gap-4 rounded-card border border-default bg-surface p-6">
        <h1 className="text-lg font-semibold">{title}</h1>
        {body && <p className="text-muted">{body}</p>}
        {children}
      </section>
    </main>
  )
}

/** Who is not signed in sees this: the first account, an invite, signing in, or the demo. */
export function Gate({
  words,
  status,
  invite,
  onIn,
}: {
  words: Words
  status: Status
  invite: string | null
  onIn: (me: Person) => void
}) {
  const [code, setCode] = useState('')
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [problem, setProblem] = useState('')
  const [busy, setBusy] = useState(false)
  const [inviteOk, setInviteOk] = useState<boolean | null>(null)

  useEffect(() => {
    if (!invite) return
    api.checkInvite(invite).then(
      () => setInviteOk(true),
      () => setInviteOk(false),
    )
  }, [invite])

  async function run(e: FormEvent | null, step: () => Promise<{ me: Person }>) {
    e?.preventDefault()
    setBusy(true)
    setProblem('')
    try {
      onIn((await step()).me)
    } catch (err) {
      setProblem(message(err, words))
    } finally {
      setBusy(false)
    }
  }

  if (status.demo) {
    return (
      <Frame words={words} title={words.tryDemo} body={words.demoBody}>
        <Problem>{problem}</Problem>
        <Button variant="primary" disabled={busy} onClick={() => run(null, api.demo)}>
          {words.tryDemo}
        </Button>
      </Frame>
    )
  }

  const account = (
    <>
      <Field
        label={words.yourName}
        value={name}
        onChange={(e) => setName(e.target.value)}
        autoComplete="name"
        required
      />
      <Field
        label={words.email}
        type="email"
        value={email}
        onChange={(e) => setEmail(e.target.value)}
        autoComplete="email"
        required
      />
      <Field
        label={words.password}
        type="password"
        hint={words.passwordHint}
        value={password}
        onChange={(e) => setPassword(e.target.value)}
        autoComplete="new-password"
        minLength={10}
        required
      />
    </>
  )

  if (status.setup) {
    return (
      <Frame words={words} title={words.setupTitle} body={words.setupBody}>
        <form className="flex flex-col gap-4" onSubmit={(e) => run(e, () => api.setup(code, name, email, password))}>
          <Field
            label={words.code}
            value={code}
            onChange={(e) => setCode(e.target.value)}
            autoComplete="off"
            required
          />
          {account}
          <Problem>{problem}</Problem>
          <Button variant="primary" type="submit" disabled={busy}>
            {words.create}
          </Button>
        </form>
      </Frame>
    )
  }

  if (invite) {
    return (
      <Frame words={words} title={words.joinTitle} body={inviteOk === false ? undefined : words.joinBody}>
        {inviteOk === false ? (
          <Problem>{words.inviteGone}</Problem>
        ) : (
          <form className="flex flex-col gap-4" onSubmit={(e) => run(e, () => api.join(invite, name, email, password))}>
            {account}
            <Problem>{problem}</Problem>
            <Button variant="primary" type="submit" disabled={busy || inviteOk !== true}>
              {words.join}
            </Button>
          </form>
        )}
      </Frame>
    )
  }

  return (
    <Frame words={words} title={words.signInTitle}>
      <form className="flex flex-col gap-4" onSubmit={(e) => run(e, () => api.signIn(email, password))}>
        <Field
          label={words.email}
          type="email"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          autoComplete="username"
          required
        />
        <Field
          label={words.password}
          type="password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          autoComplete="current-password"
          required
        />
        <Problem>{problem}</Problem>
        <Button variant="primary" type="submit" disabled={busy}>
          {words.signIn}
        </Button>
      </form>
    </Frame>
  )
}
