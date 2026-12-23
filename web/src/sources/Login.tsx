import { useState, type FormEvent } from 'react'
import { api, Refusal, type CareSummary, type Login, type Source } from '../api'
import type { Words } from '../i18n/words'
import { Button, Field, Problem } from '../ui'

/** Who asks, and where what is written goes. Without https others can read it, and that is what is said. */
export function loginLine(words: Words, url: string): string {
  return url.startsWith('http://') ? words.loginInClear(hostOf(url)) : words.loginAsked(hostOf(url))
}

function hostOf(url: string): string {
  try {
    return new URL(url).host
  } catch {
    return url
  }
}

/** The user name and the password a site asks for. */
export function LoginFields({
  words,
  login,
  onChange,
  autoFocus,
}: {
  words: Words
  login: Login
  onChange: (l: Login) => void
  autoFocus?: boolean
}) {
  return (
    <>
      <Field
        label={words.loginName}
        value={login.name}
        onChange={(e) => onChange({ ...login, name: e.target.value })}
        autoComplete="off"
        autoCapitalize="none"
        spellCheck={false}
        autoFocus={autoFocus}
      />
      <Field
        label={words.loginPassword}
        type="password"
        value={login.password}
        onChange={(e) => onChange({ ...login, password: e.target.value })}
        autoComplete="off"
      />
    </>
  )
}

/** Gives a followed source its name and password. The server tries them first: a wrong one is said here. */
export function LoginForm({
  words,
  source,
  onSaved,
  onCancel,
}: {
  words: Words
  source: Source
  onSaved: (r: { sources: Source[]; care: CareSummary }) => void
  onCancel?: () => void
}) {
  const [login, setLogin] = useState<Login>({ name: '', password: '' })
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  async function save(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setProblem('')
    try {
      onSaved(await api.setLogin(source.id, login))
    } catch (err) {
      const known = err instanceof Refusal ? words.sourceRefused[err.code] || err.message : ''
      setProblem(known || words.offline)
      setBusy(false)
    }
  }
  return (
    <form className="flex flex-col gap-3" onSubmit={save}>
      {source.url.startsWith('http://') && <p className="text-meta text-default">{loginLine(words, source.url)}</p>}
      <LoginFields words={words} login={login} onChange={setLogin} autoFocus={!!onCancel} />
      <Problem>{problem}</Problem>
      <div className="flex justify-end gap-2">
        {onCancel && (
          <Button size="sm" onClick={onCancel}>
            {words.cancel}
          </Button>
        )}
        <Button size="sm" variant="primary" type="submit" disabled={busy || (!login.name && !login.password)}>
          {busy ? words.loginTrying : words.save}
        </Button>
      </div>
    </form>
  )
}
