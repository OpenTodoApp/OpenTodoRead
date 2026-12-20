import { useEffect, useState, type FormEvent } from 'react'
import { api, Refusal, type Person, type Rule, type RuleAction, type RuleField, type Source } from './api'
import type { Words } from './i18n/words'
import { Dialog } from './Reader'
import { Button, Field, Problem } from './ui'

export function Settings({
  words,
  me,
  demo,
  sources,
  onClose,
  onOut,
}: {
  words: Words
  me: Person
  demo: boolean
  sources: Source[]
  onClose: () => void
  onOut: () => void
}) {
  const [people, setPeople] = useState<Person[]>([])
  const [link, setLink] = useState('')
  const [note, setNote] = useState('')
  const [problem, setProblem] = useState('')
  const [old, setOld] = useState('')
  const [fresh, setFresh] = useState('')
  const owner = me.role === 'owner'

  useEffect(() => {
    if (owner)
      api.people().then(
        (r) => setPeople(r.people),
        () => {},
      )
  }, [owner])

  function fail(e: unknown) {
    setProblem(e instanceof Refusal && e.message ? e.message : words.offline)
  }

  async function importFile(file: File) {
    setProblem('')
    try {
      const r = await api.importOPML(await file.text())
      setNote(words.imported(r.added))
    } catch (e) {
      fail(e)
    }
  }

  async function changePassword(e: FormEvent) {
    e.preventDefault()
    setProblem('')
    try {
      await api.password(old, fresh)
      setOld('')
      setFresh('')
      setNote(words.passwordChanged)
    } catch (err) {
      fail(err)
    }
  }

  return (
    <Dialog title={words.settings} words={words} onClose={onClose}>
      <Problem>{problem}</Problem>
      {note && (
        <p role="status" className="rounded-lg bg-green px-3 py-2 text-sm text-on-green">
          {note}
        </p>
      )}

      <section className="flex flex-col gap-2">
        <h3 className="font-semibold">{words.you}</h3>
        <p className="text-soft">
          {me.name}
          {!me.demo && ` · ${me.email}`}
        </p>
        <div>
          <Button onClick={() => api.signOut().finally(onOut)}>{words.signOut}</Button>
        </div>
      </section>

      <section className="flex flex-col gap-2 border-t border-line pt-4">
        <h3 className="font-semibold">{words.importExport}</h3>
        {!demo && <p className="text-sm text-soft">{words.importBody}</p>}
        <div className="flex flex-wrap gap-2">
          {!demo && (
            <label className="cursor-pointer rounded-lg bg-well px-3 py-1.5 hover:bg-line">
              {words.importFile}
              <input
                type="file"
                accept=".opml,.xml,text/xml,text/x-opml"
                className="sr-only"
                onChange={(e) => e.target.files?.[0] && void importFile(e.target.files[0])}
              />
            </label>
          )}
          <a href="/api/v1/opml" download className="rounded-lg bg-well px-3 py-1.5 hover:bg-line">
            {words.exportFile}
          </a>
        </div>
      </section>

      <Rules words={words} sources={sources} onNote={setNote} onFail={fail} />

      {owner && !demo && (
        <section className="flex flex-col gap-2 border-t border-line pt-4">
          <h3 className="font-semibold">{words.people}</h3>
          <p className="text-sm text-soft">{words.peopleBody}</p>
          <ul className="flex flex-col gap-1">
            {people.map((p) => (
              <li key={p.id} className="flex items-center justify-between gap-2">
                <span>
                  {p.name} <span className="text-sm text-soft">{p.email}</span>
                </span>
                {p.role === 'owner' ? (
                  <span className="text-sm text-soft">{words.owner}</span>
                ) : (
                  <Button
                    kind="plain"
                    onClick={() =>
                      api.removePerson(p.id).then(() => setPeople((list) => list.filter((x) => x.id !== p.id)), fail)
                    }
                  >
                    {words.remove}
                  </Button>
                )}
              </li>
            ))}
          </ul>
          <div>
            <Button onClick={() => api.invite().then((r) => setLink(r.link), fail)}>{words.invite}</Button>
          </div>
          {link && (
            <p className="text-sm">
              {words.copied}{' '}
              <input
                readOnly
                value={link}
                className="mt-1 w-full rounded-lg bg-well px-2 py-1 font-mono text-xs"
                onFocus={(e) => e.target.select()}
              />
            </p>
          )}
        </section>
      )}

      {!demo && (
        <form className="flex flex-col gap-3 border-t border-line pt-4" onSubmit={changePassword}>
          <h3 className="font-semibold">{words.changePassword}</h3>
          <Field
            label={words.oldPassword}
            type="password"
            value={old}
            onChange={(e) => setOld(e.target.value)}
            autoComplete="current-password"
            required
          />
          <Field
            label={words.newPassword}
            type="password"
            hint={words.passwordHint}
            value={fresh}
            onChange={(e) => setFresh(e.target.value)}
            autoComplete="new-password"
            minLength={10}
            required
          />
          <div>
            <Button type="submit">{words.changePassword}</Button>
          </div>
        </form>
      )}
    </Dialog>
  )
}

function Rules({
  words,
  sources,
  onNote,
  onFail,
}: {
  words: Words
  sources: Source[]
  onNote: (s: string) => void
  onFail: (e: unknown) => void
}) {
  const [rules, setRules] = useState<Rule[]>([])
  const [text, setText] = useState('')
  const [field, setField] = useState<RuleField>('title')
  const [sourceId, setSourceId] = useState('')
  const [action, setAction] = useState<RuleAction>('read')
  const [label, setLabel] = useState('')

  useEffect(() => {
    api.rules().then(
      (r) => setRules(r.rules),
      () => {},
    )
  }, [])

  const fields: Record<RuleField, string> = {
    title: words.fieldTitle,
    text: words.fieldText,
    author: words.fieldAuthor,
    any: words.fieldAny,
  }
  const actions: Record<RuleAction, string> = {
    read: words.actionRead,
    save: words.actionSave,
    label: words.actionLabel,
  }
  const sourceName = (id: string) => (id ? (sources.find((s) => s.id === id)?.name ?? '') : words.anySource)

  async function add(e: FormEvent) {
    e.preventDefault()
    const list = text
      .split(',')
      .map((w) => w.trim())
      .filter(Boolean)
    try {
      const r = await api.addRule({
        sourceId,
        field,
        words: list,
        action,
        label: action === 'label' ? label : undefined,
      })
      setRules((all) => [...all, { ...r.rule, hits: r.applied }])
      setText('')
      setLabel('')
      onNote(words.applied(r.applied))
    } catch (err) {
      onFail(err)
    }
  }

  const select = 'rounded-lg bg-well px-2 py-1.5'
  return (
    <section className="flex flex-col gap-3 border-t border-line pt-4">
      <h3 className="font-semibold">{words.rules}</h3>
      <p className="text-sm text-soft">{words.rulesBody}</p>
      {rules.length === 0 ? (
        <p className="text-sm text-soft">{words.noRules}</p>
      ) : (
        <ul className="flex flex-col gap-1">
          {rules.map((r) => (
            <li key={r.id} className="flex items-center justify-between gap-2">
              <span className="min-w-0">
                <span className="font-medium">{r.words.join(', ')}</span>{' '}
                <span className="text-sm text-soft">
                  · {fields[r.field]} · {sourceName(r.sourceId)} → {actions[r.action]}
                  {r.label ? ` “${r.label}”` : ''} · {words.hits(r.hits)}
                </span>
              </span>
              <Button
                kind="plain"
                onClick={() =>
                  api.deleteRule(r.id).then(() => setRules((all) => all.filter((x) => x.id !== r.id)), onFail)
                }
              >
                {words.remove}
              </Button>
            </li>
          ))}
        </ul>
      )}
      <form className="flex flex-col gap-3" onSubmit={add}>
        <Field
          label={words.ruleWords}
          hint={words.ruleWordsHint}
          value={text}
          onChange={(e) => setText(e.target.value)}
          required
        />
        <div className="flex flex-wrap items-center gap-2 text-sm">
          <label className="flex items-center gap-1.5">
            {words.ruleIn}
            <select className={select} value={field} onChange={(e) => setField(e.target.value as RuleField)}>
              {(Object.keys(fields) as RuleField[]).map((f) => (
                <option key={f} value={f}>
                  {fields[f]}
                </option>
              ))}
            </select>
          </label>
          <label className="flex items-center gap-1.5">
            {words.ruleFrom}
            <select className={`${select} max-w-48`} value={sourceId} onChange={(e) => setSourceId(e.target.value)}>
              <option value="">{words.anySource}</option>
              {sources.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name}
                </option>
              ))}
            </select>
          </label>
          <label className="flex items-center gap-1.5">
            {words.ruleDo}
            <select className={select} value={action} onChange={(e) => setAction(e.target.value as RuleAction)}>
              {(Object.keys(actions) as RuleAction[]).map((a) => (
                <option key={a} value={a}>
                  {actions[a]}
                </option>
              ))}
            </select>
          </label>
          {action === 'label' && (
            <input
              aria-label={words.newLabel}
              placeholder={words.newLabel}
              value={label}
              onChange={(e) => setLabel(e.target.value)}
              maxLength={40}
              required
              className={`${select} w-36`}
            />
          )}
        </div>
        <div>
          <Button type="submit">{words.addRule}</Button>
        </div>
      </form>
    </section>
  )
}
