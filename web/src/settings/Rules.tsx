import { useEffect, useId, useMemo, useState, type KeyboardEvent } from 'react'
import {
  api,
  Refusal,
  type Item,
  type Rule,
  type RuleAction,
  type RuleField,
  type Source,
  type Suggestion,
} from '../api'
import type { Words } from '../i18n/words'
import {
  Button,
  Chip,
  hueOf,
  Icon,
  Notice,
  SegmentedControl,
  Select,
  SettingRow,
  SettingsSection,
  type IconName,
} from '../ui'
import type { PageProps } from './page'

type Draft = Omit<Rule, 'id' | 'hits'>
const empty: Draft = { sourceId: '', field: 'title', words: [], except: [], action: 'read', label: '' }
const actionIcon: Record<RuleAction, IconName> = { read: 'check', keep: 'bookmark', label: 'tag' }

/** The rules, as a builder that reads as a sentence: these words, there, from that source, then this. What a rule
 * would take is shown while it is made, from the articles already there. No AI on this page. */
export function Rules({ words, onNote, onFail }: PageProps) {
  const [rules, setRules] = useState<Rule[]>([])
  const [sources, setSources] = useState<Source[]>([])
  const [labels, setLabels] = useState<string[]>([])
  const [suggestions, setSuggestions] = useState<Suggestion[]>([])
  // The rule being made, or changed when editing names it.
  const [draft, setDraft] = useState<Draft>(empty)
  const [editing, setEditing] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [problem, setProblem] = useState('')

  useEffect(() => {
    api.rules().then((r) => setRules(r.rules), onFail)
    api.sources().then((r) => setSources(r.sources), onFail)
    api.labels().then((r) => setLabels(r.labels.map((l) => l.label)), onFail)
    api.suggestions().then((r) => setSuggestions(r.suggestions), onFail)
    // Once, when the page opens: onFail is a new function on every render of the settings.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const fields: Record<RuleField, string> = {
    title: words.fieldTitle,
    text: words.fieldText,
    author: words.fieldAuthor,
    any: words.fieldAny,
  }
  const actions: Record<RuleAction, string> = {
    read: words.actionRead,
    keep: words.actionKeep,
    label: words.actionLabel,
  }
  const sourceName = (id: string) => (id ? (sources.find((s) => s.id === id)?.name ?? '') : words.anySource)

  function edit(r: Rule) {
    setEditing(r.id)
    setDraft({
      sourceId: r.sourceId,
      field: r.field,
      words: r.words,
      except: r.except,
      action: r.action,
      label: r.label ?? '',
    })
    setProblem('')
    document.getElementById('rule-builder')?.scrollIntoView?.({ behavior: 'smooth', block: 'start' })
  }

  function done() {
    setEditing(null)
    setDraft(empty)
    setProblem('')
  }

  async function keep() {
    setBusy(true)
    setProblem('')
    const r = { ...draft, label: draft.action === 'label' ? draft.label : undefined }
    try {
      if (editing) {
        const { rule, applied } = await api.changeRule(editing, r)
        setRules((all) => all.map((x) => (x.id === editing ? rule : x)))
        onNote(words.applied(applied))
      } else {
        const { rule, applied } = await api.addRule(r)
        setRules((all) => [...all, rule])
        onNote(words.applied(applied))
      }
      done()
    } catch (err) {
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
    } finally {
      setBusy(false)
    }
  }

  function take(g: Suggestion) {
    setEditing(null)
    setDraft({ ...empty, sourceId: g.sourceId, words: [g.word] })
    setSuggestions((list) => list.filter((x) => x.key !== g.key))
    document.getElementById('rule-builder')?.scrollIntoView?.({ behavior: 'smooth', block: 'start' })
  }

  function decline(g: Suggestion) {
    setSuggestions((list) => list.filter((x) => x.key !== g.key))
    api.dismiss(g.key).catch(onFail)
  }

  return (
    <>
      <SettingsSection title={words.rules} bare>
        {rules.length === 0 && (
          <p className="py-4 text-meta text-muted">{suggestions.length > 0 ? words.noRulesSuggested : words.noRules}</p>
        )}
        <ul className="divide-y divide-soft">
          {rules.map((r) => (
            <RuleCard
              key={r.id}
              rule={r}
              words={words}
              where={fields[r.field]}
              from={sourceName(r.sourceId)}
              action={actions[r.action]}
              editing={editing === r.id}
              onEdit={() => edit(r)}
              onRemove={() =>
                api.deleteRule(r.id).then(() => {
                  setRules((all) => all.filter((x) => x.id !== r.id))
                  if (editing === r.id) done()
                }, onFail)
              }
            />
          ))}
        </ul>
      </SettingsSection>

      {suggestions.length > 0 && (
        <SettingsSection title={words.suggested} description={words.suggestedLine}>
          {suggestions.slice(0, 5).map((g) => (
            <SettingRow
              key={g.key}
              label={words.suggestion(g.word, g.source, g.skipped)}
              control={
                <>
                  <Button size="sm" onClick={() => take(g)}>
                    {words.makeRule}
                  </Button>
                  <Button size="sm" variant="ghost" onClick={() => decline(g)}>
                    {words.notNow}
                  </Button>
                </>
              }
              inline
            />
          ))}
        </SettingsSection>
      )}

      <div id="rule-builder" className="scroll-mt-6">
        <SettingsSection title={editing ? words.editRule : words.newRule} description={words.newRuleLine}>
          <Builder
            words={words}
            draft={draft}
            sources={sources}
            labels={labels}
            fields={fields}
            actions={actions}
            onChange={(patch) => setDraft((d) => ({ ...d, ...patch }))}
          />
          {problem && (
            <div className="pb-4">
              <Notice tone="danger">{problem}</Notice>
            </div>
          )}
          <div className="flex justify-end gap-2 py-4">
            {(editing || draft.words.length > 0) && (
              <Button variant="ghost" onClick={done}>
                {words.cancel}
              </Button>
            )}
            <Button
              variant="primary"
              disabled={busy || draft.words.length === 0 || (draft.action === 'label' && !draft.label?.trim())}
              onClick={() => void keep()}
            >
              {editing ? words.saveRule : words.addRule}
            </Button>
          </div>
        </SettingsSection>
      </div>
    </>
  )
}

/** A kept rule, read as a sentence: what it does, its words, where, from which source, and how often it acted. */
function RuleCard({
  rule,
  words,
  where,
  from,
  action,
  editing,
  onEdit,
  onRemove,
}: {
  rule: Rule
  words: Words
  where: string
  from: string
  action: string
  editing: boolean
  onEdit: () => void
  onRemove: () => void
}) {
  const [sure, setSure] = useState(false)
  const word = (w: string) => (
    <span key={w} className="rounded-chip border border-soft bg-sunken px-1.5 text-meta text-default">
      {w}
    </span>
  )
  return (
    <li
      aria-current={editing || undefined}
      className={`-mx-2 flex flex-wrap items-center gap-x-4 gap-y-1 rounded-control px-2 py-3 ${editing ? 'bg-accent-soft/40' : ''}`}
    >
      <div className="min-w-0 basis-full space-y-1.5 sm:basis-0 sm:flex-1">
        <p className="flex flex-wrap items-center gap-1.5 text-body text-strong">
          <Icon name={actionIcon[rule.action]} className="text-muted" />
          <span className="font-medium">{action}</span>
          {rule.label && (
            <Chip hue={hueOf(rule.label)}>
              <span>{rule.label}</span>
            </Chip>
          )}
          <span className="text-muted">·</span>
          {rule.words.map(word)}
          {rule.except.length > 0 && <span className="text-muted">{words.butNot}</span>}
          {rule.except.map(word)}
        </p>
        <p className="text-meta text-muted">
          {where} · {from} · {words.hits(rule.hits)}
        </p>
      </div>
      <div className="-ms-2 flex items-center gap-1 sm:ms-0">
        <Button size="sm" variant="ghost" onClick={onEdit}>
          {words.rename}
        </Button>
        <Button
          size="sm"
          variant={sure ? 'danger' : 'ghost'}
          onClick={() => (sure ? onRemove() : setSure(true))}
          onBlur={() => setSure(false)}
        >
          {sure ? words.removeSure : words.remove}
        </Button>
      </div>
    </li>
  )
}

/** The rule being made: its words as chips, where to look, which source, what to do, and what it would take. */
function Builder({
  words,
  draft,
  sources,
  labels,
  fields,
  actions,
  onChange,
}: {
  words: Words
  draft: Draft
  sources: Source[]
  labels: string[]
  fields: Record<RuleField, string>
  actions: Record<RuleAction, string>
  onChange: (patch: Partial<Draft>) => void
}) {
  const id = { hint: useId(), source: useId(), label: useId(), list: useId() }
  const folders = useMemo(() => {
    const m = new Map<string, Source[]>()
    for (const s of sources) m.set(s.folder, [...(m.get(s.folder) ?? []), s])
    return [...m.entries()].sort(([a], [b]) => (a === '' ? 1 : b === '' ? -1 : a.localeCompare(b)))
  }, [sources])
  const preview = usePreview(draft)

  /** A word typed with a dash before it, as in a search, is one to leave out. */
  function add(more: string[]) {
    const wanted = more.filter((w) => undashed(w) === w)
    const out = more.filter((w) => undashed(w) !== w).map(undashed)
    onChange({ words: joined(draft.words, wanted), except: joined(draft.except, out) })
  }

  return (
    <div className="divide-y divide-soft">
      <div className="space-y-4 py-4">
        <WordsField
          words={words}
          label={words.ruleWords}
          hint={id.hint}
          placeholder={words.wordsPlaceholder}
          list={draft.words}
          onAdd={add}
          onRemove={(w) => onChange({ words: draft.words.filter((x) => x !== w) })}
        />
        <WordsField
          words={words}
          label={words.ruleExcept}
          hint={id.hint}
          out
          list={draft.except}
          onAdd={(more) => onChange({ except: joined(draft.except, more.map(undashed)) })}
          onRemove={(w) => onChange({ except: draft.except.filter((x) => x !== w) })}
        />
        <p id={id.hint} className="text-meta text-muted">
          {words.ruleWordsHint}
        </p>
      </div>
      <SettingRow
        label={words.ruleIn}
        control={
          <SegmentedControl
            label={words.ruleIn}
            value={draft.field}
            onChange={(field) => onChange({ field })}
            options={(Object.keys(fields) as RuleField[]).map((f) => ({ id: f, label: fields[f] }))}
          />
        }
      />
      <SettingRow
        label={words.ruleFrom}
        htmlFor={id.source}
        control={
          <Select
            id={id.source}
            className="max-w-64"
            value={draft.sourceId}
            onChange={(e) => onChange({ sourceId: e.target.value })}
          >
            <option value="">{words.anySource}</option>
            {folders.map(([folder, list]) =>
              folder ? (
                <optgroup key={folder} label={folder}>
                  {list.map((s) => (
                    <option key={s.id} value={s.id}>
                      {s.name}
                    </option>
                  ))}
                </optgroup>
              ) : (
                list.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.name}
                  </option>
                ))
              ),
            )}
          </Select>
        }
      />
      <SettingRow
        label={words.ruleDo}
        control={
          <div className="flex flex-col items-stretch gap-2 sm:items-end">
            <SegmentedControl
              label={words.ruleDo}
              value={draft.action}
              onChange={(action) => onChange({ action })}
              options={(Object.keys(actions) as RuleAction[]).map((a) => ({
                id: a,
                label: actions[a],
                icon: actionIcon[a],
              }))}
            />
            {draft.action === 'label' && (
              <>
                <input
                  id={id.label}
                  aria-label={words.labelName}
                  placeholder={words.labelName}
                  value={draft.label ?? ''}
                  onChange={(e) => onChange({ label: e.target.value })}
                  maxLength={40}
                  list={id.list}
                  className="ui-input sm:w-56"
                />
                <datalist id={id.list}>
                  {labels.map((l) => (
                    <option key={l} value={l} />
                  ))}
                </datalist>
              </>
            )}
          </div>
        }
      />
      {preview && <Preview words={words} preview={preview} />}
    </div>
  )
}

/** A word without the dash that leaves it out in a search; the dash of "-50%" is part of it. */
const undashed = (w: string) => w.replace(/^-(?=[\p{L}"“„«])/u, '')

/** list with the words of more it does not have yet, at most as many as a rule holds. */
function joined(list: string[], more: string[]): string[] {
  const all = [...list]
  for (const w of more) if (!all.some((x) => x.toLowerCase() === w.toLowerCase())) all.push(w)
  return all.slice(0, 20)
}

/** Words as chips: Enter or a comma, outside quotes, ends one; Backspace in an empty field takes the last back. */
function WordsField({
  words,
  label,
  hint,
  out = false,
  placeholder = '',
  list,
  onAdd,
  onRemove,
}: {
  words: Words
  label: string
  /** The id of the text that says how to write them. */
  hint: string
  /** Words to leave out: they do not look like those looked for. */
  out?: boolean
  placeholder?: string
  list: string[]
  onAdd: (more: string[]) => void
  onRemove: (w: string) => void
}) {
  const id = useId()
  const [typed, setTyped] = useState('')

  function add(text: string) {
    const more = (text.match(/(?:["“„«][^"“”»]*["“”»]?|[^,])+/g) ?? []).map((w) => w.trim()).filter(Boolean)
    if (more.length) onAdd(more)
    setTyped('')
  }

  function change(text: string) {
    const quoted = (text.match(/["“”„«»]/g) ?? []).length % 2 === 1
    if (text.endsWith(',') && !quoted) add(text)
    else setTyped(text)
  }

  function key(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === 'Enter' && typed.trim()) {
      e.preventDefault()
      add(typed)
    } else if (e.key === 'Backspace' && !typed && list.length) onRemove(list[list.length - 1])
  }

  return (
    <div className="space-y-2">
      <label htmlFor={id} className="block text-body font-medium text-strong">
        {label}
      </label>
      <div className="flex min-h-10 flex-wrap max-md:min-h-11 items-center gap-1.5 rounded-control border border-input bg-surface px-2 py-1.5 focus-within:border-focus focus-within:ring-2 focus-within:ring-focus/30">
        {list.map((w) => (
          <span
            key={w}
            className={`inline-flex items-center gap-1 rounded-chip border py-0.5 ps-2 pe-1 text-meta ${out ? 'border-soft bg-sunken text-default' : 'border-transparent bg-accent-soft text-on-accent-soft'}`}
          >
            {w}
            <button
              type="button"
              aria-label={words.removeWord(w)}
              className="cursor-pointer rounded-full p-0.5 hover:bg-hover max-md:-mx-3 max-md:-my-3 max-md:p-4"
              onClick={() => onRemove(w)}
            >
              <Icon name="x" size="xs" />
            </button>
          </span>
        ))}
        <input
          id={id}
          value={typed}
          onChange={(e) => change(e.target.value)}
          onKeyDown={key}
          onBlur={() => typed.trim() && add(typed)}
          placeholder={list.length ? '' : placeholder}
          aria-describedby={hint}
          maxLength={100}
          className="min-w-32 flex-1 bg-transparent px-1 py-0.5 text-body text-default outline-none placeholder:text-faint"
        />
      </div>
    </div>
  )
}

type Preview = { matches: number; days: number; items: Item[] }

/** What the draft would take, asked a moment after it stops changing. */
function usePreview(draft: Draft): Preview | null {
  const [preview, setPreview] = useState<{ for: string; got: Preview } | null>(null)
  const sig = JSON.stringify({ ...draft, label: undefined, action: 'read' })
  useEffect(() => {
    if (draft.words.length === 0) return
    let live = true
    const t = setTimeout(() => {
      api.previewRule({ ...draft, action: 'read', label: undefined }).then(
        (got) => live && setPreview({ for: sig, got }),
        () => {},
      )
    }, 250)
    return () => {
      live = false
      clearTimeout(t)
    }
    // sig says everything the preview depends on.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [sig])
  return draft.words.length > 0 && preview?.for === sig ? preview.got : null
}

function Preview({ words, preview }: { words: Words; preview: Preview }) {
  return (
    <div role="status" className="space-y-2 py-4">
      <p className="text-meta text-default">{words.preview(preview.matches, preview.days)}</p>
      {preview.items.length > 0 && (
        <ul className="space-y-1">
          {preview.items.map((it) => (
            <li key={it.id} className="flex min-w-0 gap-2 text-meta">
              <span className="shrink-0 text-muted">{it.source}</span>
              <span className="min-w-0 truncate text-default">{it.title}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
