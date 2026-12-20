import { useEffect, useId, useState, type FormEvent } from 'react'
import { api, type Rule, type RuleAction, type RuleField, type Source } from '../api'
import { Button, Select, SettingRow, SettingsSection } from '../ui'
import type { PageProps } from './page'

export function Rules({ words, onNote, onFail }: PageProps) {
  const [rules, setRules] = useState<Rule[]>([])
  const [sources, setSources] = useState<Source[]>([])
  const [ai, setAI] = useState(false)
  const [text, setText] = useState('')
  const [field, setField] = useState<RuleField>('title')
  const [sourceId, setSourceId] = useState('')
  const [action, setAction] = useState<RuleAction>('read')
  const [label, setLabel] = useState('')
  const [sentence, setSentence] = useState('')
  const [drafting, setDrafting] = useState(false)
  const ids = { words: useId(), field: useId(), source: useId(), action: useId(), label: useId(), sentence: useId() }

  useEffect(() => {
    api.rules().then(
      (r) => setRules(r.rules),
      () => {},
    )
    api.sources().then(
      (r) => setSources(r.sources),
      () => {},
    )
    api.ai().then(
      (c) => setAI(c.ready),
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

  async function draft(e: FormEvent) {
    e.preventDefault()
    setDrafting(true)
    try {
      const r = (await api.draftRule(sentence)).rule
      setText(r.words.join(', '))
      setField(r.field)
      setSourceId(r.sourceId)
      setAction(r.action)
      setLabel(r.label ?? '')
      onNote(words.drafted)
    } catch (err) {
      onFail(err)
    } finally {
      setDrafting(false)
    }
  }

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

  return (
    <>
      <SettingsSection title={words.rules} bare>
        {rules.length === 0 && <p className="py-4 text-meta text-muted">{words.noRules}</p>}
        {rules.map((r) => (
          <SettingRow
            key={r.id}
            label={r.words.join(', ')}
            description={`${fields[r.field]} · ${sourceName(r.sourceId)} → ${actions[r.action]}${r.label ? ` “${r.label}”` : ''} · ${words.hits(r.hits)}`}
            control={
              <Button
                size="sm"
                onClick={() =>
                  api.deleteRule(r.id).then(() => setRules((all) => all.filter((x) => x.id !== r.id)), onFail)
                }
              >
                {words.remove}
              </Button>
            }
            inline
          />
        ))}
      </SettingsSection>
      {ai && (
        <SettingsSection title={words.fromSentence} description={words.fromSentenceLine}>
          <form onSubmit={draft}>
            <SettingRow
              label={words.ruleSentence}
              description={words.ruleSentenceHint}
              htmlFor={ids.sentence}
              control={
                <>
                  <input
                    id={ids.sentence}
                    className="ui-input w-64"
                    value={sentence}
                    onChange={(e) => setSentence(e.target.value)}
                    maxLength={500}
                    required
                  />
                  <Button type="submit" disabled={drafting}>
                    {drafting ? '…' : words.draft}
                  </Button>
                </>
              }
            />
          </form>
        </SettingsSection>
      )}
      <SettingsSection title={words.newRule} description={words.newRuleLine}>
        <form className="divide-y divide-soft" onSubmit={add}>
          <SettingRow
            label={words.ruleWords}
            description={words.ruleWordsHint}
            htmlFor={ids.words}
            control={
              <input
                id={ids.words}
                className="ui-input"
                value={text}
                onChange={(e) => setText(e.target.value)}
                required
              />
            }
          />
          <SettingRow
            label={words.ruleIn}
            htmlFor={ids.field}
            control={
              <Select id={ids.field} value={field} onChange={(e) => setField(e.target.value as RuleField)}>
                {(Object.keys(fields) as RuleField[]).map((f) => (
                  <option key={f} value={f}>
                    {fields[f]}
                  </option>
                ))}
              </Select>
            }
          />
          <SettingRow
            label={words.ruleFrom}
            htmlFor={ids.source}
            control={
              <Select
                id={ids.source}
                className="max-w-64"
                value={sourceId}
                onChange={(e) => setSourceId(e.target.value)}
              >
                <option value="">{words.anySource}</option>
                {sources.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.name}
                  </option>
                ))}
              </Select>
            }
          />
          <SettingRow
            label={words.ruleDo}
            htmlFor={ids.action}
            control={
              <>
                <Select id={ids.action} value={action} onChange={(e) => setAction(e.target.value as RuleAction)}>
                  {(Object.keys(actions) as RuleAction[]).map((a) => (
                    <option key={a} value={a}>
                      {actions[a]}
                    </option>
                  ))}
                </Select>
                {action === 'label' && (
                  <input
                    aria-label={words.newLabel}
                    placeholder={words.newLabel}
                    value={label}
                    onChange={(e) => setLabel(e.target.value)}
                    maxLength={40}
                    required
                    className="ui-input w-40"
                  />
                )}
              </>
            }
          />
          <div className="flex justify-end py-4">
            <Button variant="primary" type="submit">
              {words.addRule}
            </Button>
          </div>
        </form>
      </SettingsSection>
    </>
  )
}
