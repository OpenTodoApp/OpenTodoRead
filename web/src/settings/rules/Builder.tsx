import { useMemo, useState, type ReactNode } from 'react'
import type { RuleAction, RuleCondition, RuleKind, RuleUntil, Source } from '../../api'
import type { Words } from '../../i18n/words'
import { Button, hueOf, Icon, SegmentedControl, Select } from '../../ui'
import {
  ACTIONS,
  actionIcon,
  blockIcon,
  blockOf,
  BLOCKS,
  isLength,
  isPaid,
  isWords,
  newBlock,
  type BlockId,
  type Do,
  type Draft,
} from './model'
import { Removable, WordsField } from './WordsField'

const card = 'rounded-card border border-soft bg-surface max-lg:rounded-phone-card max-lg:border-0'
const KINDS: RuleKind[] = ['article', 'podcast', 'newsletter']

/** A rule as a path to follow with the eye: an article arrives, it meets these conditions one after the other, then
 * this happens to it (proposal A of Proposals/rule-builder). */
export function Builder({
  words,
  draft,
  sources,
  labels,
  ai,
  written = false,
  onChange,
}: {
  words: Words
  draft: Draft
  sources: Source[]
  labels: string[]
  /** There is an AI to judge what an article is about. */
  ai: boolean
  /** The AI wrote the draft from a sentence: what it does comes first among what can be done, and adding a condition waits
   * behind its plus, so that the whole rule is in sight. */
  written?: boolean
  onChange: (d: Draft) => void
}) {
  // The block just added takes the keyboard; the first one does when the builder opens empty.
  const [added, setAdded] = useState(draft.when[0]?.key)
  const set = (key: number, c: RuleCondition) =>
    onChange({ ...draft, when: draft.when.map((x) => (x.key === key ? { ...c, key } : x)) })

  const [adding, setAdding] = useState(!written)
  const [first] = useState<Do[]>(() => (written ? draft.then.map((a) => a.do) : []))

  const firstWords = draft.when.find((c) => isWords(blockOf(c)))

  function add(id: BlockId) {
    const block = newBlock(id)
    setAdded(block.key)
    onChange({ ...draft, when: [...draft.when, block] })
  }

  /** A word typed with a dash before it, as in a search, is one to leave out: it goes in a block of its own. */
  function setWords(c: Draft['when'][number], values: string[]) {
    if (isLength(c) || isPaid(c)) return
    const out = c.not ? [] : values.filter((w) => undashed(w) !== w).map(undashed)
    if (!out.length) return set(c.key, { ...c, values })
    const when = draft.when.map((x) =>
      x.key === c.key ? { ...c, values: values.filter((w) => undashed(w) === w) } : x,
    )
    const at = when.findIndex((x) => x.field === c.field && 'not' in x && x.not)
    const there = when[at]
    if (there && 'values' in there) when[at] = { ...there, values: [...new Set([...there.values, ...out])] }
    else when.push({ ...newBlock(c.field as BlockId), field: c.field, not: true, values: out })
    onChange({ ...draft, when })
  }

  return (
    <div>
      <p className="flex items-center gap-2 ps-4 text-body font-medium text-strong">
        <Icon name="inbox" className="text-muted" /> {words.ruleStarts}
      </p>
      {draft.when.map((c, i) => {
        const id = blockOf(c)
        const name = words.ruleFields[id]
        return (
          <div
            key={c.key}
            className="transition-transform duration-200 motion-reduce:transition-none starting:-translate-y-1"
          >
            <Joint>{i ? words.ruleJoin.and : words.ruleJoin.with}</Joint>
            <Block
              id={id}
              name={name}
              removeLabel={words.ruleRemoveCondition(name)}
              onRemove={
                draft.when.length > 1
                  ? () => onChange({ ...draft, when: draft.when.filter((x) => x.key !== c.key) })
                  : undefined
              }
              how={
                <Select
                  aria-label={words.ruleOpOf(name)}
                  className="ui-input--quiet"
                  value={isLength(c) ? c.field : c.not ? 'not' : 'is'}
                  onChange={(e) =>
                    set(
                      c.key,
                      isLength(c)
                        ? { ...c, field: e.target.value as 'longer' | 'shorter' }
                        : { ...c, not: e.target.value === 'not' || undefined },
                    )
                  }
                >
                  {isPaid(c) ? (
                    <>
                      <option value="is">{words.rulePaid.yes}</option>
                      <option value="not">{words.rulePaid.no}</option>
                    </>
                  ) : isLength(c) ? (
                    <>
                      <option value="longer">{words.ruleOps.longer}</option>
                      <option value="shorter">{words.ruleOps.shorter}</option>
                    </>
                  ) : (
                    <>
                      <option value="is">{isWords(id) ? words.ruleOps.has : words.ruleOps.is}</option>
                      <option value="not">{isWords(id) ? words.ruleOps.hasNot : words.ruleOps.isNot}</option>
                    </>
                  )}
                </Select>
              }
            >
              {isPaid(c) ? null : isLength(c) ? (
                <span className="flex items-center gap-2 text-body text-default">
                  <input
                    type="number"
                    min={1}
                    max={1440}
                    aria-label={words.ruleMinutes}
                    className="ui-input w-24"
                    autoFocus={added === c.key}
                    value={c.minutes || ''}
                    onChange={(e) =>
                      set(c.key, { ...c, minutes: Math.min(1440, Math.max(0, Math.floor(Number(e.target.value)))) })
                    }
                  />
                  {words.ruleMinutes}
                </span>
              ) : c.field === 'about' ? (
                <textarea
                  rows={1}
                  aria-label={name}
                  className="ui-input block field-sizing-content max-h-40 min-h-10 resize-none py-2 max-md:min-h-11 max-md:py-2.5"
                  autoFocus={added === c.key && !c.values.length}
                  maxLength={200}
                  placeholder={words.ruleAboutPlaceholder}
                  value={c.values[0] ?? ''}
                  onChange={(e) => {
                    const about = e.target.value.replace(/\n/g, ' ')
                    set(c.key, { ...c, values: about.trim() ? [about] : [] })
                  }}
                />
              ) : c.field === 'kind' ? (
                <span className="flex flex-wrap gap-2">
                  {KINDS.map((k) => {
                    const on = c.values.includes(k)
                    return (
                      <button
                        key={k}
                        type="button"
                        aria-pressed={on}
                        onClick={() =>
                          set(c.key, { ...c, values: on ? c.values.filter((v) => v !== k) : [...c.values, k] })
                        }
                        className={`inline-flex min-h-8 cursor-pointer items-center gap-1.5 rounded-control border px-3 text-meta font-medium max-md:min-h-11 ${on ? 'border-transparent bg-accent-soft text-on-accent-soft' : 'border-soft text-default hover:bg-hover'}`}
                      >
                        {on && <Icon name="check" size="xs" />}
                        {words.ruleKinds[k]}
                      </button>
                    )
                  })}
                </span>
              ) : c.field === 'source' || c.field === 'folder' ? (
                <Chosen
                  words={words}
                  name={name}
                  folders={c.field === 'folder'}
                  sources={sources}
                  values={c.values}
                  onChange={(values) => set(c.key, { ...c, values })}
                />
              ) : (
                <WordsField
                  words={words}
                  label={`${name}: ${words.ruleAddWord}`}
                  placeholder={words.ruleAddMore}
                  hint={c === firstWords ? words.ruleWordsHint : undefined}
                  list={c.values}
                  or={words.ruleOr}
                  out={c.not}
                  autoFocus={added === c.key && !c.values.length}
                  onChange={(values) => setWords(c, values)}
                />
              )}
            </Block>
          </div>
        )
      })}
      {draft.when.length < 12 && !adding && (
        <Joint>
          <button
            type="button"
            className="relative inline-flex cursor-pointer items-center gap-1 hover:text-strong max-md:after:absolute max-md:after:-inset-x-3 max-md:after:-inset-y-3"
            onClick={() => setAdding(true)}
          >
            <Icon name="plus" size="xs" /> {words.ruleAddCondition}
          </button>
        </Joint>
      )}
      {draft.when.length < 12 && adding && (
        <>
          <Joint>
            <Icon name="plus" size="xs" />
          </Joint>
          <div
            role="group"
            aria-label={words.ruleAddCondition}
            className="flex flex-wrap gap-1 rounded-card border border-dashed border-default p-2 max-lg:rounded-phone-card"
          >
            {BLOCKS.filter((id) => (id === 'paid' ? !draft.when.some(isPaid) : ai || id !== 'about')).map((id) => (
              <button
                key={id}
                type="button"
                onClick={() => add(id)}
                className="inline-flex min-h-8 cursor-pointer items-center gap-1.5 rounded-control px-2.5 text-meta font-medium text-default hover:bg-hover max-md:min-h-11"
              >
                <Icon name={blockIcon[id]} className="text-muted" /> {words.ruleFields[id]}
              </button>
            ))}
          </div>
        </>
      )}
      <Joint>{words.ruleJoin.then}</Joint>
      <Actions
        words={words}
        first={first}
        then={draft.then}
        labels={labels}
        onChange={(then) => onChange({ ...draft, then })}
      />
    </div>
  )
}

/** The line from a block to the next, with the word that joins them. */
function Joint({ children }: { children: ReactNode }) {
  return (
    <div className="flex h-9 items-center ps-7">
      <span aria-hidden="true" className="h-full border-s border-strong" />
      <span className="-ms-3 rounded-full border border-default bg-surface px-2 py-px text-hint text-muted max-lg:bg-ground">
        {children}
      </span>
    </div>
  )
}

function Block({
  id,
  name,
  how,
  removeLabel,
  onRemove,
  children,
}: {
  id: BlockId
  name: string
  how: ReactNode
  removeLabel: string
  onRemove?: () => void
  children: ReactNode
}) {
  return (
    <div role="group" aria-label={name} className={`${card} p-3`}>
      <div className="flex min-h-8 items-center gap-3">
        <span data-hue="blue" className="grid size-8 shrink-0 place-items-center rounded-control bg-hue-soft text-hue">
          <Icon name={blockIcon[id]} />
        </span>
        <span className="flex min-w-0 flex-1 items-center gap-1">
          <b className="shrink-0 text-body font-semibold text-strong">{name}</b>
          {how}
        </span>
        {onRemove && (
          <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={removeLabel} onClick={onRemove}>
            <Icon name="x" />
          </Button>
        )}
      </div>
      {children && <div className="mt-2 sm:ps-11">{children}</div>}
    </div>
  )
}

/** Sources, or folders, as chips, with a list to add one. */
function Chosen({
  words,
  name,
  folders,
  sources,
  values,
  onChange,
}: {
  words: Words
  name: string
  folders: boolean
  sources: Source[]
  values: string[]
  onChange: (values: string[]) => void
}) {
  const inFolders = useMemo(() => {
    const m = new Map<string, Source[]>()
    for (const s of sources) m.set(s.folder, [...(m.get(s.folder) ?? []), s])
    return [...m.entries()].sort(([a], [b]) => (a === '' ? 1 : b === '' ? -1 : a.localeCompare(b)))
  }, [sources])
  const free = (list: Source[]) =>
    list
      .filter((s) => !values.includes(s.id))
      .map((s) => (
        <option key={s.id} value={s.id}>
          {s.name}
        </option>
      ))
  return (
    <div className="flex flex-wrap items-center gap-1.5">
      {values.map((v) => {
        const label = folders ? v : (sources.find((s) => s.id === v)?.name ?? words.ruleGone)
        return (
          <Removable
            key={v}
            hue={hueOf(label)}
            label={words.removeWord(label)}
            onRemove={() => onChange(values.filter((x) => x !== v))}
          >
            {label}
          </Removable>
        )
      })}
      {values.length < 20 && (
        <Select
          aria-label={`${name}: ${words.ruleAddMore}`}
          className="w-auto max-w-56"
          value=""
          onChange={(e) => e.target.value && onChange([...values, e.target.value])}
        >
          <option value="">{words.ruleAddMore}</option>
          {folders
            ? inFolders
                .filter(([f]) => f && !values.includes(f))
                .map(([f]) => (
                  <option key={f} value={f}>
                    {f}
                  </option>
                ))
            : inFolders.map(([f, list]) =>
                f ? (
                  <optgroup key={f} label={f}>
                    {free(list)}
                  </optgroup>
                ) : (
                  free(list)
                ),
              )}
        </Select>
      )}
    </div>
  )
}

/** What happens to the article: any of four things, those with a choice opening it in place. */
function Actions({
  words,
  first,
  then,
  labels,
  onChange,
}: {
  words: Words
  /** Those to list before the others. */
  first: Do[]
  then: RuleAction[]
  labels: string[]
  onChange: (then: RuleAction[]) => void
}) {
  const has = (d: Do) => then.some((a) => a.do === d)
  const named = then.flatMap((a) => (a.do === 'label' && a.label ? [a.label] : []))
  const later = then.find((a) => a.do === 'later')
  function toggle(d: Do) {
    if (has(d)) return onChange(then.filter((a) => a.do !== d))
    // What is marked read is not among what waits: one takes the other's place.
    const rest = then.filter((a) => !((d === 'read' && a.do === 'later') || (d === 'later' && a.do === 'read')))
    onChange([...rest, d === 'label' ? { do: d, label: '' } : d === 'later' ? { do: d, until: 'someday' } : { do: d }])
  }
  return (
    <div className={`${card} divide-y divide-soft overflow-hidden`}>
      {[...new Set([...first, ...ACTIONS])].map((d) => {
        const on = has(d)
        return (
          <div key={d}>
            <button
              type="button"
              aria-pressed={on}
              onClick={() => toggle(d)}
              className={`flex min-h-13 w-full cursor-pointer items-center gap-3 px-4 focus-visible:-outline-offset-2 text-start text-body font-medium ${on ? 'text-strong' : 'text-default hover:bg-hover'}`}
            >
              <span className={on ? 'text-accent' : 'text-muted'}>
                <Icon name={actionIcon[d]} size="md" />
              </span>
              <span className="min-w-0 flex-1">{words.ruleActions[d]}</span>
              <span
                aria-hidden="true"
                className={`grid size-5 place-items-center rounded-full ${on ? 'bg-accent text-on-accent' : 'border border-strong'}`}
              >
                {on && <Icon name="check" size="xs" />}
              </span>
            </button>
            {on && d === 'label' && (
              <div className="px-4 pb-4 sm:ps-13">
                <WordsField
                  words={words}
                  label={words.labelName}
                  placeholder={named.length ? words.ruleAddMore : words.labelName}
                  list={named}
                  max={5}
                  length={40}
                  options={labels}
                  onChange={(list) =>
                    onChange([
                      ...then.filter((a) => a.do !== 'label'),
                      ...(list.length ? list : ['']).map((label) => ({ do: 'label' as const, label })),
                    ])
                  }
                />
              </div>
            )}
            {later && d === 'later' && (
              <div className="px-4 pb-4 sm:ps-13">
                <SegmentedControl<RuleUntil>
                  className="w-full sm:w-80"
                  label={words.ruleActions.later}
                  value={later.until}
                  onChange={(until) => onChange(then.map((a) => (a.do === 'later' ? { ...a, until } : a)))}
                  options={(['tomorrow', 'weekend', 'someday'] as const).map((id) => ({
                    id,
                    label: words.ruleUntil[id],
                  }))}
                />
              </div>
            )}
          </div>
        )
      })}
    </div>
  )
}

/** A word without the dash that leaves it out in a search; the dash of "-50%" is part of it. */
const undashed = (w: string) => w.replace(/^-(?=[\p{L}"“„«])/u, '')
