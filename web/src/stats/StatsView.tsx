import { useState, type ReactNode } from 'react'
import type { Insight, InsightKind, Price, Stats, StatsPeriod } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { useWide } from '../settings/route'
import { Button, hueOf, Icon, SegmentedControl, type IconName } from '../ui'
import { bucketsOf, change, dayOf, stepOf } from './buckets'
import { Columns, Field, fieldShape, Growth, Ranks, Week } from './charts'
import { Prices } from './Prices'

/** Where an insight's button leads. */
export type StatsGoal =
  | { to: 'sources'; care?: 'never' | 'quiet' | 'broken' }
  | { to: 'memory'; about: string }
  | { to: 'settings'; section: 'today' | 'ai' }

const icons: Record<InsightKind, IconName> = {
  never: 'rss',
  hours: 'clock',
  subject: 'library',
  broken: 'rss',
  five_good: 'sparkles',
  five_poor: 'sparkles',
  few: 'star',
  more: 'trending-up',
  fewer: 'activity',
}

/** The statistics, "Il campo" (proposal A of Proposals/stats, chosen by the maintainer): every article of the period is
 * a dot, a column is a day, and the few that were opened and kept are the lit strip at the foot. The three numbers
 * above are its legend. Then what Read noticed, each with something to do where there is something, then a chapter per
 * subject with everything that is counted. */
export function StatsView({
  words,
  lang,
  stats,
  demo,
  loading,
  onPeriod,
  onGo,
  onPrices,
  onMenu,
}: {
  words: Words
  lang: string
  stats: Stats
  demo?: boolean
  /** Another period is on its way: the numbers of this one stay, dimmed. */
  loading?: StatsPeriod | null
  onPeriod: (p: StatsPeriod) => void
  onGo: (g: StatsGoal) => void
  onPrices: (prices: Record<string, Price>) => Promise<void>
  onMenu: () => void
}) {
  const w = words.stats
  const [pricing, setPricing] = useState(false)
  const roomy = useWide('(min-width: 40rem)')
  const n = (v: number) => v.toLocaleString(lang)
  const long = (date: string) => dayOf(date).toLocaleDateString(lang, { day: 'numeric', month: 'long' })
  const days = countedDays(stats)
  const step = stepOf(days.length)
  const cols = bucketsOf(days, step, lang)
  const t = stats.totals
  const none = t.arrived + t.opened + t.kept === 0
  const shape = fieldShape(cols, roomy)
  const tip = (day: string, v: ReactNode) => (
    <>
      <span className="text-muted">{day}</span> {v}
    </>
  )
  const axis = <Dates from={days[0].date} to={stats.to} long={long} />

  const legend = [
    {
      name: w.arrived,
      value: t.arrived,
      dot: 'bg-stat-rest',
      more: w.fromSources(stats.sources.all),
      was: stats.before?.arrived,
    },
    { name: w.opened, value: t.opened, dot: 'bg-stat-mid', more: w.reading(t.minutes), was: stats.before?.opened },
    {
      name: w.kept,
      value: t.kept,
      dot: 'bg-stat-top',
      more: stats.memory.fresh ? w.withMarks(stats.memory.fresh) : '',
      was: stats.before?.kept,
    },
  ]
  const sum = (m: Record<string, number>, via?: string) =>
    via ? (m[via] ?? 0) : Object.values(m).reduce((a, b) => a + b, 0)
  const asks = [stats.asked.searches, stats.asked.questions, stats.asked.memory]
  const tokens = stats.ai.tokensIn + stats.ai.tokensOut
  const megabytes = (b: number) =>
    `${(b / 1048576).toLocaleString(lang, { maximumFractionDigits: b < 10485760 ? 1 : 0 })} MB`
  // As many as fill whole rows of three, unless there are fewer.
  const insights = stats.insights.slice(0, stats.insights.length >= 6 ? 6 : 3)

  return (
    <main aria-label={w.title} className="min-w-0 flex-1 overflow-y-auto lg:min-h-0">
      <div className="mx-auto flex max-w-[72rem] flex-col gap-10 px-4 pt-4 pb-20 lg:px-10 lg:pt-8">
        <header className="flex flex-wrap items-center gap-x-3 gap-y-3">
          <Button
            variant="ghost"
            size="sm"
            className="ui-btn--icon -ml-2 lg:hidden"
            aria-label={words.menu}
            onClick={onMenu}
          >
            <Icon name="menu" />
          </Button>
          <h1 className="text-h1 text-strong">{w.title}</h1>
          <HelpLink words={words} page="statistics" topic={w.title} className="mr-auto" />
          <SegmentedControl
            label={w.period}
            className="max-sm:w-full max-sm:*:min-h-10"
            value={loading ?? stats.period}
            onChange={onPeriod}
            options={(['7', '30', '365', 'all'] as const).map((id) => ({ id, label: w.periods[id] }))}
          />
        </header>
        <div
          aria-busy={!!loading}
          className={`flex flex-col gap-10 motion-safe:transition-opacity ${loading ? 'opacity-50' : ''}`}
        >
          <section className="flex flex-col gap-8">
            <dl className="grid grid-cols-3 gap-4 lg:max-w-[48rem] lg:gap-10">
              {legend.map((l) => {
                const moved = change(l.value, l.was)
                return (
                  <div key={l.name} className="flex flex-col gap-1">
                    <dt className="flex items-center gap-2 text-body text-default">
                      <span aria-hidden="true" className={`size-2.5 rounded-full ${l.dot}`} />
                      {l.name}
                    </dt>
                    <dd className="text-[1.75rem] leading-none font-semibold tracking-[-0.03em] text-strong lg:text-[3.25rem]">
                      {n(l.value)}
                    </dd>
                    {l.more && <dd className="text-meta text-muted">{l.more}</dd>}
                    {moved !== null && (
                      <dd className="text-meta text-muted">
                        {roomy ? w.against(moved) : `${moved > 0 ? '+' : ''}${moved}%`}
                      </dd>
                    )}
                  </div>
                )
              })}
            </dl>
            {none ? (
              <p className="max-w-[60ch] border-t border-default pt-4 text-body text-muted">{w.empty}</p>
            ) : (
              <div>
                <Field
                  cols={cols}
                  shape={shape}
                  label={w.field(n(t.arrived), n(t.opened), n(t.kept))}
                  tip={(c) => tip(c.label, w.tip(c.arrived, c.opened, c.kept))}
                />
                {axis}
                <p className="mt-4 text-meta text-muted">
                  {w.dot(shape.per)}, {w.column[step]}
                  {stats.since && stats.since > stats.from && ` ${w.since(long(stats.since))} ${w.archive}`}
                  {demo && ` ${w.sample}`}
                </p>
              </div>
            )}
          </section>
          {insights.length > 0 && (
            <ul
              aria-label={w.noticed}
              className={`grid gap-3 ${['', '', 'md:grid-cols-2'][insights.length] ?? 'md:grid-cols-3'}`}
            >
              {insights.map((i) => (
                <Noticed key={i.kind} insight={i} words={words} lang={lang} onGo={onGo} />
              ))}
            </ul>
          )}
          {(t.opened > 0 || stats.five.chosen > 0) && (
            <Chapter title={w.how} lead={w.howLead}>
              <Part title={w.when} wide>
                <Week
                  cells={stats.week}
                  days={weekDays(lang)}
                  label={w.whenLabel}
                  tip={(d, h, v) => tip(`${d} ${h}:00`, w.whenTip(v))}
                />
              </Part>
              <Part title={w.each[step]}>
                <div>
                  <Columns
                    data={cols.map((c) => ({ label: c.label, value: c.opened }))}
                    label={`${w.opened}: ${n(t.opened)}`}
                    tip={(d, v) => tip(d, w.whenTip(v))}
                  />
                  {axis}
                </div>
              </Part>
              <Part title={w.five}>
                <Facts
                  rows={[
                    [w.fiveChosen, n(stats.five.chosen)],
                    [w.fiveOpened, n(stats.five.opened)],
                    [w.fiveDays, n(stats.five.days)],
                    [w.fiveMore, n(stats.five.more)],
                    [w.fiveLess, n(stats.five.less)],
                  ]}
                />
              </Part>
            </Chapter>
          )}
          {stats.sources.all > 0 && (
            <Chapter title={w.sources} lead={w.sourcesLead}>
              <Part title={w.top}>
                {stats.sources.top.length === 0 ? (
                  <p className="text-body text-muted">{w.topNone}</p>
                ) : (
                  <Ranks
                    rows={stats.sources.top.map((s) => ({
                      name: (
                        <>
                          <span
                            aria-hidden="true"
                            data-hue={hueOf(s.name)}
                            className="me-2 inline-block size-2 rounded-full bg-hue-solid"
                          />
                          {s.name}
                        </>
                      ),
                      value: s.opened,
                      // What was opened may have arrived before the counting, or before the period.
                      text: s.arrived >= s.opened ? w.of(n(s.opened), n(s.arrived)) : n(s.opened),
                    }))}
                  />
                )}
              </Part>
              <Part title={w.care}>
                <Facts
                  onGo={onGo}
                  rows={[
                    [w.never, n(stats.sources.never), { to: 'sources', care: 'never' }],
                    [w.quiet, n(stats.sources.quiet), { to: 'sources', care: 'quiet' }],
                    [w.broken, n(stats.sources.broken), { to: 'sources', care: 'broken' }],
                    [w.loud, n(stats.sources.loud)],
                  ]}
                />
              </Part>
            </Chapter>
          )}
          <Chapter title={w.memory} lead={w.memoryLead}>
            {stats.memory.all === 0 ? (
              <p className="text-body text-muted md:col-span-2">{w.memoryNone}</p>
            ) : (
              <>
                <Part title={w.memoryAll(n(stats.memory.all))}>
                  <div>
                    <Growth
                      values={cols.map((c) => c.memory)}
                      labels={cols.map((c) => c.label)}
                      label={w.memoryGrew(cols[0].memory, stats.memory.all)}
                      tip={(d, v) => tip(d, w.memoryAll(n(v)))}
                    />
                    {axis}
                  </div>
                  <Facts
                    rows={[
                      [w.marks, n(stats.memory.highlights)],
                      [w.notes, n(stats.memory.notes)],
                      [w.echoes, n(stats.memory.echoes)],
                    ]}
                  />
                </Part>
                <Part title={w.about}>
                  <Ranks
                    rows={stats.memory.subjects.map((s) => ({
                      name: s.category ? s.category.split('/').join(' / ') : w.unplaced,
                      value: s.count,
                      text: w.fresh(n(s.count), s.fresh),
                      soft: !s.category,
                    }))}
                  />
                </Part>
              </>
            )}
          </Chapter>
          {(asks.some((m) => sum(m) > 0) ||
            stats.asked.calls > 0 ||
            stats.mail.newsletters > 0 ||
            stats.opentodo.linked) && (
            <Chapter title={w.asked} lead={w.askedLead}>
              <Part title={w.ask}>
                <Facts
                  rows={[
                    [w.searches, n(sum(asks[0]))],
                    [w.questions, n(sum(asks[1]))],
                    [w.knows, n(sum(asks[2]))],
                    [w.byAgents, n(asks.reduce((a, m) => a + sum(m, 'mcp'), 0))],
                    [w.byCli, n(asks.reduce((a, m) => a + sum(m, 'cli'), 0))],
                  ]}
                />
              </Part>
              <Part title={w.around}>
                <Facts
                  rows={[
                    [w.newsletters, n(stats.mail.newsletters)],
                    [w.letters, n(stats.mail.letters)],
                    ...(stats.opentodo.linked
                      ? ([
                          [w.sent, n(stats.opentodo.sent)],
                          [w.done, n(stats.opentodo.done)],
                        ] as [string, string][])
                      : []),
                  ]}
                />
              </Part>
              {stats.asked.tools.length > 0 && (
                <Part title={`${w.tools}: ${w.calls(n(stats.asked.calls))}`} wide>
                  <Ranks
                    rows={stats.asked.tools.map((x) => ({
                      name: <code className="font-mono text-meta">{x.name}</code>,
                      value: x.count,
                      text: n(x.count),
                    }))}
                  />
                </Part>
              )}
            </Chapter>
          )}
          <Chapter title={w.machine} lead={w.machineLead}>
            <Part
              title={
                tokens === 0
                  ? 'AI'
                  : stats.ai.cost === undefined
                    ? w.tokens(n(tokens))
                    : w.tokensCost(
                        n(tokens),
                        stats.ai.cost.toLocaleString(lang, { minimumFractionDigits: 2, maximumFractionDigits: 2 }),
                      )
              }
            >
              {tokens === 0 ? (
                <p className="text-body text-muted">{w.noAI}</p>
              ) : (
                <Ranks
                  rows={stats.ai.tasks.map((x) => ({
                    name: w.tasks[x.name] ?? x.name,
                    value: x.tokensIn + x.tokensOut,
                    text: n(x.tokensIn + x.tokensOut),
                  }))}
                />
              )}
              {tokens > 0 ? (
                <Button variant="link" className="self-start" onClick={() => setPricing(true)}>
                  {w.writePrices}
                </Button>
              ) : (
                !stats.ai.ready &&
                !demo && (
                  <Button variant="link" className="self-start" onClick={() => onGo({ to: 'settings', section: 'ai' })}>
                    {w.setAI}
                  </Button>
                )
              )}
            </Part>
            <Part title={w.server}>
              <Facts
                rows={[
                  [w.fetches, n(stats.server.fetches)],
                  ...(stats.server.fetches
                    ? ([
                        [
                          w.fetchesWell,
                          (1 - stats.server.failed / stats.server.fetches).toLocaleString(lang, {
                            style: 'percent',
                            maximumFractionDigits: 1,
                          }),
                        ],
                      ] as [string, string][])
                    : []),
                  [w.space, megabytes(stats.server.bytes)],
                  ...(stats.server.grewSince && stats.server.grew > 0
                    ? ([[w.grew(long(stats.server.grewSince)), megabytes(stats.server.grew)]] as [string, string][])
                    : []),
                ]}
              />
            </Part>
          </Chapter>
          {!none && (
            <details className="border-t border-default pt-6">
              <summary className="cursor-pointer py-2 text-body font-semibold text-strong">{w.numbers}</summary>
              <div className="mt-4 overflow-x-auto">
                <table className="w-full text-body tabular-nums">
                  <thead className="text-left text-meta text-muted">
                    <tr>
                      {[w.date, w.arrived, w.opened, w.kept, w.minutes].map((h, i) => (
                        <th key={h} scope="col" className={`py-2 pe-4 font-medium ${i ? 'text-right' : ''}`}>
                          {h}
                        </th>
                      ))}
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-soft">
                    {cols.toReversed().map((c) => (
                      <tr key={c.date}>
                        <th scope="row" className="py-1.5 pe-4 text-left font-normal whitespace-nowrap text-default">
                          {c.label}
                        </th>
                        {[c.arrived, c.opened, c.kept, c.minutes].map((v, i) => (
                          <td key={i} className="py-1.5 pe-4 text-right text-default">
                            {n(v)}
                          </td>
                        ))}
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </details>
          )}
        </div>
      </div>
      {pricing && (
        <Prices
          words={words}
          models={stats.ai.models}
          prices={stats.ai.prices}
          onSave={onPrices}
          onClose={() => setPricing(false)}
        />
      )}
    </main>
  )
}

/** Short names of the days of the week, Monday first. */
function weekDays(lang: string): string[] {
  return Array.from({ length: 7 }, (_, i) => new Date(2026, 5, 1 + i).toLocaleDateString(lang, { weekday: 'short' }))
}

function said(i: Insight, words: Words, lang: string): { title: string; why: string; act?: string; goal?: StatsGoal } {
  const w = words.stats.insights
  const [n, count, percent] = [i.n ?? 0, i.count ?? 0, i.percent ?? 0]
  const hour = (h: number) => new Date(2026, 0, 1, h).toLocaleTimeString(lang, { hour: 'numeric', minute: '2-digit' })
  switch (i.kind) {
    case 'never':
      return { ...w.never(n, count.toLocaleString(lang), percent), goal: { to: 'sources', care: 'never' } }
    case 'broken':
      return { ...w.broken(n, count), goal: { to: 'sources', care: 'broken' } }
    case 'hours':
      return w.hours(percent, hour(i.from ?? 0), hour(i.until ?? 0))
    case 'subject': {
      const name = (i.name ?? '').split('/').at(-1) ?? ''
      return { ...w.subject(name, n, count), goal: { to: 'memory', about: name } }
    }
    case 'five_poor':
      return { ...w.five_poor(percent), goal: { to: 'settings', section: 'today' } }
    case 'five_good':
      return w.five_good(percent)
    case 'few':
      return w.few(n, count, percent)
    case 'more':
      return w.more(percent)
    case 'fewer':
      return w.fewer(percent)
  }
}

function Noticed({
  insight,
  words,
  lang,
  onGo,
}: {
  insight: Insight
  words: Words
  lang: string
  onGo: (g: StatsGoal) => void
}) {
  const { title, why, act, goal } = said(insight, words, lang)
  return (
    <li className="flex flex-col gap-1.5 rounded-surface border border-default bg-surface p-4">
      <Icon name={icons[insight.kind]} size="sm" className="text-accent" />
      <h2 className="text-title text-strong">{title}</h2>
      <p className="flex-1 text-body text-muted">{why}</p>
      {act && goal && (
        <Button variant="link" className="self-start" onClick={() => onGo(goal)}>
          {act}
        </Button>
      )}
    </li>
  )
}

function Dates({ from, to, long }: { from: string; to: string; long: (d: string) => string }) {
  return (
    <div className="mt-2 flex justify-between text-hint text-muted">
      <span>{long(from)}</span>
      <span>{long(to)}</span>
    </div>
  )
}

function Chapter({ title, lead, children }: { title: string; lead: string; children: ReactNode }) {
  return (
    <section className="grid gap-x-10 gap-y-5 border-t border-default pt-6 lg:grid-cols-[15rem_minmax(0,1fr)]">
      <div className="flex flex-col gap-2">
        <h2 className="text-h2 text-strong">{title}</h2>
        <p className="max-w-[40ch] text-body text-muted">{lead}</p>
      </div>
      <div className="grid min-w-0 gap-x-10 gap-y-8 md:grid-cols-2">{children}</div>
    </section>
  )
}

function Part({ title, wide, children }: { title: string; wide?: boolean; children: ReactNode }) {
  return (
    <div className={`flex min-w-0 flex-col gap-3 ${wide ? 'md:col-span-2' : ''}`}>
      <h3 className="text-body font-semibold text-strong">{title}</h3>
      {children}
    </div>
  )
}

type Fact = [name: string, value: string, goal?: StatsGoal]

/** Numbers by name; one that leads somewhere is a link, unless it is nothing. */
function Facts({ rows, onGo }: { rows: Fact[]; onGo?: (g: StatsGoal) => void }) {
  return (
    <dl className="flex flex-col divide-y divide-soft">
      {rows.map(([k, v, goal]) => (
        <div key={k} className="flex items-baseline gap-3 py-2 text-body max-lg:min-h-11">
          <dt className="min-w-0 flex-1 text-default">
            {goal && onGo && v !== '0' ? (
              <Button variant="link" onClick={() => onGo(goal)}>
                {k}
              </Button>
            ) : (
              k
            )}
          </dt>
          <dd className="text-strong tabular-nums">{v}</dd>
        </div>
      ))}
    </dl>
  )
}

/** The days there are numbers for: those before the counting began would be an empty field. At least two weeks. */
function countedDays({ days, since }: Stats): Stats['days'] {
  const first = since ? days.findIndex((d) => d.date >= since) : 0
  return days.slice(Math.max(0, Math.min(first, days.length - 14)))
}
