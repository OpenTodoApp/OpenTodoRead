import { useEffect, useId, useState, type FormEvent } from 'react'
import { api, type Token } from '../api'
import { Button, SettingRow, SettingsSection } from '../ui'
import type { PageProps } from './page'

export function Tokens({ words, onFail }: PageProps) {
  const [tokens, setTokens] = useState<Token[]>([])
  const [name, setName] = useState('')
  const [made, setMade] = useState<{ name: string; secret: string } | null>(null)
  const nameId = useId()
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
  const copyable = 'ui-input font-mono text-meta'
  return (
    <>
      <SettingsSection title={words.tokens} bare>
        {tokens.length === 0 && <p className="py-4 text-meta text-muted">{words.noTokens}</p>}
        {tokens.map((t) => (
          <SettingRow
            key={t.id}
            label={t.name}
            description={t.used ? words.lastUsed(day(t.used)) : words.neverUsed}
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
      <SettingsSection title={words.newToken}>
        <form onSubmit={make}>
          <SettingRow
            label={words.tokenName}
            description={words.tokenNameHint}
            htmlFor={nameId}
            control={
              <>
                <input
                  id={nameId}
                  className="ui-input w-48"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  maxLength={60}
                  required
                />
                <Button type="submit">{words.makeToken}</Button>
              </>
            }
          />
        </form>
      </SettingsSection>
    </>
  )
}
