import { useState, type FormEvent } from 'react'
import { api, Refusal, type Person, type Status } from './api'
import type { Words } from './i18n/words'
import { LINKS } from './links'
import { ServerButton } from './ServerButton'
import { FEEDBACK_EMAIL } from './settings/feedback'
import { canSignIn, START, useEnded } from './signin'
import { Button, Field, Logo, Problem } from './ui'
import { WebsiteLink } from './WebsiteLink'

function message(e: unknown, words: Words): string {
  if (e instanceof Refusal) return e.code === 'offline' ? words.offline : e.message
  return words.offline
}

/** Tall enough for a finger. */
const CONTACT = 'inline-flex min-h-11 items-center underline hover:text-default'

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
      <p className="flex items-center justify-center gap-1.5 text-meta text-muted">
        <a className={CONTACT} href={LINKS.contact} target="_blank" rel="noopener noreferrer">
          {words.contactUs}
        </a>
        ·
        <a className={CONTACT} href={`mailto:${FEEDBACK_EMAIL}`}>
          {FEEDBACK_EMAIL}
        </a>
      </p>
    </main>
  )
}

/** Who is not signed in sees this: the first account, signing in, or the demo. */
export function Gate({ words, status, onIn }: { words: Words; status: Status; onIn: (me: Person) => void }) {
  const [code, setCode] = useState('')
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const ended = useEnded(words)
  const [problem, setProblem] = useState('')
  const fromProvider = ended && !problem ? words.ssoEnded[ended] : ''
  const [busy, setBusy] = useState(false)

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
        <ServerButton label={words.ownServer} size="md" />
        <WebsiteLink className="ui-btn--md" />
      </Frame>
    )
  }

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
          <Problem>{problem}</Problem>
          <Button variant="primary" type="submit" disabled={busy}>
            {words.create}
          </Button>
        </form>
        <ServerButton label={words.changeServer} variant="ghost" />
      </Frame>
    )
  }

  const { sso } = status
  if (sso?.only) {
    return (
      <Frame words={words} title={words.signInTitle}>
        <Problem>{fromProvider}</Problem>
        {canSignIn() ? (
          <a className="ui-btn ui-btn--primary ui-btn--lg" href={START}>
            {words.signInWith(sso.name)}
          </a>
        ) : (
          <p className="text-muted">{words.ssoInBrowser(sso.name)}</p>
        )}
        <ServerButton label={words.changeServer} variant="ghost" />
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
        <Button variant="primary" size="lg" type="submit" disabled={busy}>
          {words.signIn}
        </Button>
      </form>
      <Problem>{fromProvider}</Problem>
      {sso && canSignIn() && (
        <a className="ui-btn ui-btn--secondary ui-btn--lg" href={START}>
          {words.signInWith(sso.name)}
        </a>
      )}
      <ServerButton label={words.changeServer} variant="ghost" />
    </Frame>
  )
}
