import { useEffect, useId, useState, type FormEvent } from 'react'
import { api, type Token } from '../api'
import { Button, SettingRow, SettingsSection } from '../ui'
import type { PageProps } from './page'

/** What to copy after making a token or an app's password: each value under what it is for. */
type Made = { app: boolean; values: { label: string; value: string; shown?: boolean }[] }

export function Tokens({ words, me, onFail }: PageProps) {
  const [tokens, setTokens] = useState<Token[]>([])
  const [made, setMade] = useState<Made | null>(null)
  const lang = document.documentElement.lang || 'en'

  useEffect(() => {
    api.tokens().then(
      (r) => setTokens(r.tokens),
      () => {},
    )
  }, [])

  async function make(name: string, app: boolean) {
    try {
      const { token, secret } = await api.addToken(name, app)
      const here = location.origin
      setTokens((list) => [token, ...list])
      setMade({
        app,
        values: app
          ? [
              { label: words.rssAppAddress, value: `${here}/api/greader.php`, shown: true },
              { label: words.rssAppUser, value: me.email, shown: true },
              { label: words.rssAppPassword, value: secret, shown: true },
            ]
          : [
              { label: token.name, value: secret },
              { label: words.cliHint, value: `otr login ${here} ${secret}`, shown: true },
              {
                label: words.mcpHint,
                value: `claude mcp add --transport http opentodoread ${here}/mcp --header "Authorization: Bearer ${secret}"`,
                shown: true,
              },
            ],
      })
      return true
    } catch (err) {
      onFail(err)
      return false
    }
  }

  const day = (iso: string) => new Date(iso).toLocaleDateString(lang, { day: 'numeric', month: 'short' })
  const used = (t: Token) => (t.used ? words.lastUsed(day(t.used)) : words.neverUsed)
  return (
    <>
      <SettingsSection title={words.tokens} bare>
        {tokens.length === 0 && <p className="py-4 text-meta text-muted">{words.noTokens}</p>}
        {tokens.map((t) => (
          <SettingRow
            key={t.id}
            label={t.name}
            description={t.app ? `${words.rssApp} · ${used(t)}` : used(t)}
            control={
              <Button
                size="sm"
                onClick={() =>
                  api.deleteToken(t.id).then(() => setTokens((list) => list.filter((x) => x.id !== t.id)), onFail)
                }
              >
                {words.remove}
              </Button>
            }
            inline
          />
        ))}
      </SettingsSection>
      {made && (
        <div
          role="status"
          className="flex flex-col gap-2 rounded-card bg-success-soft p-4 text-meta text-on-success-soft"
        >
          <p className="font-medium">{words.tokenOnce}</p>
          {made.app && <p>{words.rssAppHint}</p>}
          {made.values.map((v) => (
            <div key={v.label} className="flex flex-col gap-2">
              {v.shown && <p className="mt-1">{v.label}</p>}
              <input
                readOnly
                value={v.value}
                aria-label={v.label}
                className="ui-input font-mono text-meta"
                onFocus={(e) => e.target.select()}
              />
            </div>
          ))}
        </div>
      )}
      <NewToken
        title={words.newToken}
        label={words.tokenName}
        hint={words.tokenNameHint}
        button={words.makeToken}
        onMake={(name) => make(name, false)}
      />
      <NewToken
        title={words.newRssApp}
        label={words.rssAppName}
        hint={words.rssAppNameHint}
        button={words.makePassword}
        onMake={(name) => make(name, true)}
      />
    </>
  )
}

function NewToken({
  title,
  label,
  hint,
  button,
  onMake,
}: {
  title: string
  label: string
  hint: string
  button: string
  /** Answers whether it was made: the name then goes. */
  onMake: (name: string) => Promise<boolean>
}) {
  const [name, setName] = useState('')
  const id = useId()
  async function submit(e: FormEvent) {
    e.preventDefault()
    if (await onMake(name)) setName('')
  }
  return (
    <SettingsSection title={title}>
      <form onSubmit={submit}>
        <SettingRow
          label={label}
          description={hint}
          htmlFor={id}
          control={
            <>
              <input
                id={id}
                className="ui-input w-44"
                value={name}
                onChange={(e) => setName(e.target.value)}
                maxLength={60}
                required
              />
              <Button type="submit">{button}</Button>
            </>
          }
        />
      </form>
    </SettingsSection>
  )
}
