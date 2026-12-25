import { useState, type FormEvent } from 'react'
import { api, type Mail, type MailAddress } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon, Problem, Select } from '../ui'
import { mailProblem } from './Mail'

/** The person's own addresses whose letters come in by themselves, each for newsletters or for Later. */
export function MailAddresses({ words, mail, onChanged }: { words: Words; mail: Mail; onChanged: (m: Mail) => void }) {
  const [list, setList] = useState<MailAddress[]>(mail.addresses)
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')
  const changed = JSON.stringify(list) !== JSON.stringify(mail.addresses)
  const change = (i: number, to: Partial<MailAddress>) =>
    setList((l) => l.map((a, at) => (at === i ? { ...a, ...to } : a)))
  // An example from their own address, as most providers deliver name+anything to name.
  const [name = 'name', domain = 'example.com'] = (mail.address ?? '').split('@')
  const example = (a: MailAddress) => `${name}+${a.for === 'later' ? 'later' : 'news'}@${domain}`

  async function save(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setProblem('')
    try {
      const now = await api.mailAddresses(list.map((a) => ({ ...a, address: a.address.trim() })))
      setList(now.addresses)
      onChanged(now)
    } catch (err) {
      setProblem(mailProblem(words, err))
    } finally {
      setBusy(false)
    }
  }
  return (
    <form className="flex flex-col gap-3" onSubmit={(e) => void save(e)}>
      <div>
        <h3 className="text-body font-medium text-strong">{words.mailAddresses}</h3>
        <p className="text-meta text-muted">{words.mailAddressesLead}</p>
      </div>
      {list.length > 0 && (
        <ul className="flex flex-col gap-3">
          {list.map((a, i) => (
            <li key={i} className="flex flex-wrap items-center gap-2 sm:flex-nowrap">
              <input
                className="ui-input min-w-0 basis-full sm:flex-1 sm:basis-auto"
                type="email"
                aria-label={words.mailAddress}
                placeholder={example(a)}
                value={a.address}
                onChange={(e) => change(i, { address: e.target.value })}
                autoComplete="off"
                required
              />
              <Select
                className="min-w-0 flex-1 sm:w-36 sm:flex-none"
                aria-label={words.mailAddressFor(a.address)}
                value={a.for}
                onChange={(e) => change(i, { for: e.target.value as MailAddress['for'] })}
              >
                <option value="newsletters">{words.newsletter}</option>
                <option value="later">{words.later}</option>
              </Select>
              <Button
                variant="ghost"
                className="ui-btn--icon shrink-0"
                aria-label={words.mailAddressRemove(a.address)}
                onClick={() => setList((l) => l.filter((_, at) => at !== i))}
              >
                <Icon name="x" />
              </Button>
            </li>
          ))}
        </ul>
      )}
      <Problem>{problem}</Problem>
      <div className="flex items-center justify-between gap-2">
        <Button
          variant="ghost"
          size="sm"
          disabled={list.length >= 20}
          onClick={() =>
            setList((l) => [
              ...l,
              { address: '', for: l.some((a) => a.for === 'newsletters') ? 'later' : 'newsletters' },
            ])
          }
        >
          <Icon name="plus" />
          {words.mailAddressAdd}
        </Button>
        {changed && (
          <Button size="sm" type="submit" disabled={busy}>
            {words.save}
          </Button>
        )}
      </div>
    </form>
  )
}
