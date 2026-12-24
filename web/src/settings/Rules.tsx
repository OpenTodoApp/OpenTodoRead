import { useEffect, useState } from 'react'
import { api, Refusal, type Rule, type RuleBody, type Source, type Suggestion } from '../api'
import { HelpLink } from '../help/HelpLink'
import { Button, Icon, Notice } from '../ui'
import { Muted } from './Muted'
import type { PageProps } from './page'
import { Builder } from './rules/Builder'
import { bodyOf, draftOf, starters, type Draft } from './rules/model'
import { Proposed, RuleList, Starters } from './rules/RuleList'
import { Trial } from './rules/Trial'
import { usePreview } from './rules/usePreview'

const blank: RuleBody = { when: [{ field: 'title', values: [] }], then: [] }

/** The rules: a page that lists them, and the builder in its place while one is made or changed. The builder has an
 * address of its own (`#new`, `#<id>`), so that Back returns to the list. No AI here. */
export function Rules({ words, onNote, onFail }: PageProps) {
  const [rules, setRules] = useState<Rule[]>()
  const [sources, setSources] = useState<Source[]>([])
  const [labels, setLabels] = useState<string[]>([])
  const [suggestions, setSuggestions] = useState<Suggestion[]>([])
  const [start, setStart] = useState<RuleBody>(blank)
  const [at, setAt] = useHash()

  useEffect(() => {
    api.rules().then((r) => setRules(r.rules), onFail)
    api.sources().then((r) => setSources(r.sources), onFail)
    api.labels().then((r) => setLabels(r.labels.map((l) => l.label)), onFail)
    api.suggestions().then((r) => setSuggestions(r.suggestions), onFail)
    // Once, when the page opens: onFail is a new function on every render of the settings.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const editing = rules?.find((r) => r.id === at)

  function build(from: RuleBody) {
    setStart(from)
    setAt('new')
  }

  if (at === 'new' || editing)
    return (
      <Making
        key={at}
        words={words}
        rule={editing}
        start={editing ?? start}
        sources={sources}
        labels={labels}
        onBack={() => setAt('')}
        onKept={(rule, applied) => {
          setRules((all) => (editing ? all?.map((x) => (x.id === rule.id ? rule : x)) : [...(all ?? []), rule]))
          onNote(words.ruleKept(applied))
          setAt('')
        }}
        onRemoved={() => {
          setRules((all) => all?.filter((x) => x.id !== at))
          setAt('')
        }}
        onFail={onFail}
      />
    )

  return (
    <div className="max-w-[52rem] space-y-8">
      <Head
        title={words.rules}
        help={<HelpLink words={words} page="rules" topic={words.rules} />}
        action={
          <Button variant="primary" onClick={() => build(blank)}>
            <Icon name="plus" /> {words.newRule}
          </Button>
        }
      />
      {rules && (
        <div className="space-y-2">
          {rules.length ? (
            <RuleList
              words={words}
              rules={rules}
              sources={sources}
              onOpen={(r) => setAt(r.id)}
              onPause={(r, paused) =>
                void api.changeRule(r.id, { paused }).then(({ rule }) => {
                  setRules((all) => all?.map((x) => (x.id === rule.id ? rule : x)))
                }, onFail)
              }
            />
          ) : (
            <Starters words={words} onStart={(id) => build(starters[id])} />
          )}
          <Proposed
            words={words}
            list={suggestions}
            onTake={(g) => {
              setSuggestions((list) => list.filter((x) => x.key !== g.key))
              build({
                when: [
                  { field: 'title', values: [g.word] },
                  { field: 'source', values: [g.sourceId] },
                ],
                then: [{ do: 'read' }],
              })
            }}
            onDecline={(g) => {
              setSuggestions((list) => list.filter((x) => x.key !== g.key))
              api.dismiss(g.key).catch(onFail)
            }}
          />
        </div>
      )}
      <Muted words={words} onNote={onNote} onFail={onFail} />
    </div>
  )
}

function Head({
  title,
  help,
  back,
  action,
  below,
}: {
  title: string
  help?: React.ReactNode
  back?: React.ReactNode
  action: React.ReactNode
  below?: React.ReactNode
}) {
  return (
    <div
      className={`flex min-h-10 flex-wrap items-center gap-x-1 gap-y-3 ${back ? 'sticky top-0 z-10 -mx-4 bg-canvas px-4 py-2 max-lg:bg-ground max-lg:pt-[max(0.5rem,env(safe-area-inset-top))]' : ''}`}
    >
      {back}
      <h1 className="text-h1 text-strong max-lg:text-display">{title}</h1>
      {help}
      <div className="ms-auto flex items-center gap-2">{action}</div>
      {below}
    </div>
  )
}

/** A rule being made or changed: its path, and beside it what it would take. */
function Making({
  words,
  rule,
  start,
  sources,
  labels,
  onBack,
  onKept,
  onRemoved,
  onFail,
}: {
  words: PageProps['words']
  rule?: Rule
  start: RuleBody
  sources: Source[]
  labels: string[]
  onBack: () => void
  onKept: (rule: Rule, applied: number) => void
  onRemoved: () => void
  onFail: (e: unknown) => void
}) {
  const [draft, setDraft] = useState<Draft>(() => draftOf(start))
  const [busy, setBusy] = useState(false)
  const [sure, setSure] = useState(false)
  const [problem, setProblem] = useState('')
  const body = bodyOf(draft)
  const seen = usePreview(body)
  const ready = body && draft.then.length > 0 && draft.then.every((a) => a.do !== 'label' || a.label)

  async function keep() {
    if (!body) return
    setBusy(true)
    setProblem('')
    try {
      const { rule: kept, applied } = await (rule ? api.changeRule(rule.id, body) : api.addRule(body))
      onKept(kept, applied)
    } catch (err) {
      setProblem(err instanceof Refusal && err.message ? err.message : words.offline)
      setBusy(false)
    }
  }

  return (
    <div data-holds-notice className="@container space-y-6">
      <Head
        title={rule ? words.editRule : words.newRule}
        help={<HelpLink words={words} page="rules" topic={words.rules} />}
        back={
          <Button
            variant="ghost"
            size="sm"
            className="ui-btn--icon -ml-2 max-lg:min-h-11 max-lg:min-w-11"
            aria-label={words.rules}
            onClick={onBack}
          >
            <Icon name="arrow-left" />
          </Button>
        }
        action={
          <>
            {rule && (
              <Button
                variant={sure ? 'danger' : 'ghost'}
                onClick={() => (sure ? void api.deleteRule(rule.id).then(onRemoved, onFail) : setSure(true))}
                onBlur={() => setSure(false)}
              >
                {sure ? words.removeSure : words.remove}
              </Button>
            )}
            <Button variant="primary" disabled={busy || !ready} onClick={() => void keep()}>
              {rule ? words.saveRule : words.addRule}
            </Button>
          </>
        }
        below={
          // In a narrow window what the rule takes is at the end of the page: how many it takes stays in sight.
          seen && (
            <button
              type="button"
              className="flex min-h-8 basis-full cursor-pointer items-center gap-1.5 text-meta font-medium text-accent @2xl:hidden"
              onClick={() => document.getElementById('rule-trial')?.scrollIntoView({ behavior: 'smooth' })}
            >
              {words.ruleSeen(seen.matches, seen.total)}
              <Icon name="chevron-right" size="xs" className="rotate-90" />
            </button>
          )
        }
      />
      {problem && <Notice tone="danger">{problem}</Notice>}
      <div className="grid gap-6 @2xl:grid-cols-[minmax(0,1fr)_17rem] @4xl:grid-cols-[minmax(0,1fr)_24rem]">
        <Builder words={words} draft={draft} sources={sources} labels={labels} onChange={setDraft} />
        <div>
          <Trial words={words} body={body} seen={seen} />
        </div>
      </div>
    </div>
  )
}

/** The part of the address after #, which Back and Forward change too. */
function useHash(): [string, (to: string) => void] {
  const [hash, setHash] = useState(() => location.hash.slice(1))
  useEffect(() => {
    const on = () => setHash(location.hash.slice(1))
    addEventListener('popstate', on)
    return () => removeEventListener('popstate', on)
  }, [])
  return [
    hash,
    (to) => {
      if (to) history.pushState(null, '', `#${to}`)
      else history.replaceState(null, '', location.pathname)
      setHash(to)
      // The page scrolls beside the list of settings, or with the window on a phone.
      document.querySelector('main')?.scrollTo?.({ top: 0 })
      document.documentElement.scrollTop = 0
    },
  ]
}
