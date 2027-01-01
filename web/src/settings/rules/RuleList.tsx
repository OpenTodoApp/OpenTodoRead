import { Fragment, type ReactNode } from 'react'
import type { Rule, RuleAction, RuleCondition, RuleKind, Source, Suggestion } from '../../api'
import { useCollectionHue } from '../../collections/hues'
import type { Words } from '../../i18n/words'
import { Button, Chip, Icon, Switch } from '../../ui'
import { actionHue, actionIcon, asks, isLength, isPaid, looks, starterHue, starters, type StarterId } from './model'

const card = 'rounded-card border border-soft bg-surface max-lg:rounded-phone-card max-lg:border-0'

function Tile({ hue, icon }: { hue: ReturnType<typeof actionHue>; icon: Parameters<typeof Icon>[0]['name'] }) {
  return (
    <span data-hue={hue} className="grid size-10 shrink-0 place-items-center rounded-control bg-hue-soft text-hue">
      <Icon name={icon} size="md" />
    </span>
  )
}

/** The rules, each read as a sentence: what it does, then what it takes. A touch opens it, the switch stops it. */
export function RuleList({
  words,
  rules,
  sources,
  ai,
  onOpen,
  onPause,
}: {
  words: Words
  rules: Rule[]
  sources: Source[]
  ai: boolean
  onOpen: (r: Rule) => void
  onPause: (r: Rule, paused: boolean) => void
}) {
  const collectionHue = useCollectionHue()
  return (
    <ul className={`${card} divide-y divide-soft overflow-hidden`}>
      {rules.map((r) => (
        <li key={r.id} className="flex items-center gap-4 pe-4 has-[button:first-child:hover]:bg-hover">
          <button
            type="button"
            onClick={() => onOpen(r)}
            className="flex min-w-0 flex-1 cursor-pointer items-center gap-4 p-4 pe-0 text-start focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-focus"
          >
            <Tile hue={r.paused ? 'slate' : actionHue(r.then[0], collectionHue)} icon={actionIcon[r.then[0].do]} />
            <span className="min-w-0 flex-1">
              <span className="sr-only">{words.editRule}: </span>
              <span
                className={`flex flex-wrap items-center gap-x-1.5 gap-y-1 text-body font-medium ${r.paused ? 'text-muted' : 'text-strong'}`}
              >
                {r.then.map((a, i) => (
                  <span key={i} className="inline-flex items-center gap-1.5">
                    {i > 0 && <span className="text-muted">·</span>}
                    {a.do === 'label' ? (
                      <>
                        {words.ruleIn} <Chip hue={collectionHue(a.label)}>{a.label}</Chip>
                      </>
                    ) : (
                      said(words, a)
                    )}
                  </span>
                ))}
              </span>
              <span className="mt-1 block text-meta text-muted first-letter:uppercase">
                {r.when.map((c, i) => (
                  <Fragment key={i}>
                    {i > 0 && ` ${words.ruleJoin.and} `}
                    <Said words={words} c={c} sources={sources} />
                  </Fragment>
                ))}
              </span>
              {!r.paused && looks(r.when) && !asks(r.when) && !!r.waiting && (
                <span role="status" className="mt-1 flex items-center gap-1.5 text-meta text-muted">
                  {words.rulePaid.waiting(r.waiting)}
                </span>
              )}
              {!r.paused && asks(r.when) && (!ai || !!r.waiting) && (
                <span role="status" className="mt-1 flex items-center gap-1.5 text-meta text-muted">
                  <Icon name={ai ? 'sparkles' : 'clock'} size="xs" className={ai ? 'text-accent' : ''} />
                  {ai ? words.ruleWaiting(r.waiting ?? 0) : words.ruleNoAI}
                </span>
              )}
            </span>
            <span className="shrink-0 text-meta text-muted tabular-nums max-sm:hidden">{words.hits(r.hits)}</span>
          </button>
          <Switch
            checked={!r.paused}
            onChange={(on) => onPause(r, !on)}
            label={words.ruleOn(r.then.map((a) => said(words, a)).join(', '))}
            hideLabel
          />
        </li>
      ))}
    </ul>
  )
}

function said(words: Words, a: RuleAction): string {
  if (a.do === 'label') return `${words.ruleIn} ${a.label}`
  if (a.do === 'later') return `${words.ruleActions.later}, ${words.ruleUntil[a.until].toLowerCase()}`
  return words.ruleActions[a.do]
}

/** A condition in words: "title with SQLite or database". */
function Said({ words, c, sources }: { words: Words; c: RuleCondition; sources: Source[] }) {
  const strong = (t: string) => <b className="font-medium text-default">{t}</b>
  if (isPaid(c)) return strong(c.not ? words.rulePaid.saidNot : words.rulePaid.said)
  if (isLength(c))
    return (
      <>
        {words.ruleSay[c.field][0]} {strong(words.ruleSaidMinutes(c.minutes))}
      </>
    )
  const name = (v: string) =>
    c.field === 'source'
      ? (sources.find((s) => s.id === v)?.name ?? words.ruleGone)
      : c.field === 'kind'
        ? words.ruleKinds[v as RuleKind].toLowerCase()
        : v
  const how = words.ruleSay[c.field][c.not ? 1 : 0]
  return (
    <>
      {how}{' '}
      {c.values.map((v, i) => (
        <Fragment key={v}>
          {i > 0 && ` ${words.ruleOr} `}
          {strong(name(v))}
        </Fragment>
      ))}
    </>
  )
}

/** Where to start when there is no rule yet: four that many want, each opening the builder already filled in. */
export function Starters({ words, onStart }: { words: Words; onStart: (id: StarterId) => void }) {
  return (
    <section aria-labelledby="rule-starters">
      <h2 id="rule-starters" className="text-body font-semibold text-strong">
        {words.ruleReady}
      </h2>
      <ul className="mt-3 grid gap-2 sm:grid-cols-2">
        {(Object.keys(starters) as StarterId[]).map((id) => (
          <li key={id}>
            <button
              type="button"
              onClick={() => onStart(id)}
              className={`${card} flex h-full w-full cursor-pointer items-center gap-4 p-4 text-start hover:bg-hover`}
            >
              <Tile hue={starterHue[id]} icon={actionIcon[starters[id].then[0].do]} />
              <span className="min-w-0 flex-1">
                <span className="block text-body font-medium text-strong">{words.ruleStarters[id][0]}</span>
                <span className="mt-0.5 block text-meta text-muted">{words.ruleStarters[id][1]}</span>
              </span>
              <Icon name="chevron-right" className="text-faint" />
            </button>
          </li>
        ))}
      </ul>
    </section>
  )
}

/** Rules Read proposes from what is skipped, as rules not made yet. */
export function Proposed({
  words,
  list,
  onTake,
  onDecline,
}: {
  words: Words
  list: Suggestion[]
  onTake: (g: Suggestion) => void
  onDecline: (g: Suggestion) => void
}): ReactNode {
  return (
    <ul className="space-y-2">
      {list.map((g) => (
        <li
          key={g.key}
          className="flex items-start gap-4 rounded-card border border-dashed border-default p-4 max-lg:rounded-phone-card sm:items-center"
        >
          <span className="grid size-10 shrink-0 place-items-center text-muted">
            <Icon name="list-checks" size="md" />
          </span>
          <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-4 gap-y-3">
            <p className="min-w-0 basis-full text-body text-default sm:flex-1 sm:basis-0">
              {words.suggestion(g.word, g.source, g.skipped)}
            </p>
            <div className="flex gap-2">
              <Button size="sm" onClick={() => onTake(g)}>
                {words.makeRule}
              </Button>
              <Button size="sm" variant="ghost" onClick={() => onDecline(g)}>
                {words.notNow}
              </Button>
            </div>
          </div>
        </li>
      ))}
    </ul>
  )
}
