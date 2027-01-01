import { useMemo, useState, type ReactNode } from 'react'
import {
  api,
  fetched,
  type Care as CareGroup,
  type CareSummary,
  type Fetching,
  type FolderFor,
  type Pages,
  type Source,
  type SourcesChange,
  Refusal,
} from '../api'
import type { Words } from '../i18n/words'
import { allowToo } from '../notify/device'
import { Button, Icon, Notice, Select, Switch, type IconName } from '../ui'
import { Archive } from './Archive'
import { LoginForm } from './Login'
import { TextService } from './TextService'
import { partName } from './WatchPage'
import { Fix, Folders, type Order, orders, sorted } from './Tidy'
import { Meter, SourceAvatar, siteOf, Spark, WeeksChart } from './parts'

const groups: { id: CareGroup; icon: IconName; tone: string }[] = [
  { id: 'broken', icon: 'rotate-ccw', tone: 'bg-danger-soft text-on-danger-soft' },
  { id: 'never', icon: 'eye', tone: 'bg-warning-soft text-on-warning-soft' },
  { id: 'noisy', icon: 'volume-x', tone: 'bg-warning-soft text-on-warning-soft' },
  { id: 'quiet', icon: 'moon', tone: 'bg-sunken text-muted' },
  { id: 'loved', icon: 'heart', tone: 'bg-success-soft text-on-success-soft' },
]
const pagesWhen: Pages[] = ['opened', 'always', 'never']
const weights = [-2, -1, 0, 1, 2]
/** Up to this many are seen whole: sources need no search and no folders to filter by, articles no chart. */
const few = 5

type Props = {
  words: Words
  demo: boolean
  sources: Source[]
  care: CareSummary
  fetching: Fetching | null
  /** The list and summary after a change, or nothing to load them again. */
  onChanged: (r?: { sources: Source[]; care?: CareSummary }) => void
  onNote: (note: string) => void
  onFail: (e: unknown) => void
  /** Chooses again which links of a page without a feed are its articles. */
  onChoosePart?: (s: Source) => void
  /** The source whose card is open at first (the workbench). */
  opened?: string
  /** The care group to show first. */
  shows?: CareGroup
  /** The folders proposed for the sources without one, instead of asking for them (the workbench). */
  proposed?: FolderFor[]
  /** Opens the reader on one source's articles. */
  onOpenSource?: (id: string) => void
}

/** Two hundred sources at a glance: a sentence on the whole, the groups that need care, search and folders, a list
 * that shows how each one writes and how much of it is read, many changed at once, and a card that explains one. */
export function Care({
  words,
  demo,
  sources,
  care,
  fetching,
  onChanged,
  onNote,
  onFail,
  onChoosePart,
  opened,
  shows,
  proposed,
  onOpenSource,
}: Props) {
  const [q, setQ] = useState('')
  const [group, setGroup] = useState<CareGroup | null>(shows ?? null)
  const [folder, setFolder] = useState<string | null>(proposed ? '' : null)
  const [order, setOrder] = useState<Order>('folder')
  const [selected, setSelected] = useState<Set<string>>(new Set())
  const [open, setOpen] = useState<string | null>(opened ?? null)
  const [busy, setBusy] = useState(false)

  const folders = useMemo(() => {
    const n = new Map<string, number>()
    for (const s of sources) n.set(s.folder, (n.get(s.folder) ?? 0) + 1)
    return [...n].sort(([a], [b]) => (a === '' ? 1 : b === '' ? -1 : a.localeCompare(b)))
  }, [sources])
  const shown = useMemo(() => {
    const words = q.trim().toLowerCase()
    const list = sources.filter(
      (s) =>
        (!group || s.care === group) &&
        (folder === null || s.folder === folder) &&
        (!words || `${s.name} ${s.url} ${s.siteUrl} ${s.folder}`.toLowerCase().includes(words)),
    )
    return sorted(list, order)
  }, [sources, q, group, folder, order])
  const current = sources.find((s) => s.id === open) ?? null
  const chosen = sources.filter((s) => selected.has(s.id))

  async function change(ids: string[], what: SourcesChange, note: string) {
    setBusy(true)
    // At once: a browser asks only on a click.
    const asked = 'notify' in what && what.notify ? allowToo(words) : undefined
    try {
      const r = await api.changeSources(ids, what)
      onChanged(r)
      onNote(note)
      const not = await asked
      if (not) onFail(new Refusal(0, 'push', not))
      if ('unfollow' in what) {
        setSelected(new Set())
        if (open && ids.includes(open)) setOpen(null)
      }
    } catch (e) {
      onFail(e)
    } finally {
      setBusy(false)
    }
  }
  /** Each folder is a change of its own: what is moved stays moved when a later one fails. */
  async function file(into: { folder: string; ids: string[] }[], n: number) {
    setBusy(true)
    try {
      for (const f of into) onChanged(await api.changeSources(f.ids, { folder: f.folder }))
      setFolder(null)
      onNote(words.changedN(n))
    } catch (e) {
      onFail(e)
    } finally {
      setBusy(false)
    }
  }
  function toggle(id: string) {
    const next = new Set(selected)
    if (next.has(id)) next.delete(id)
    else next.add(id)
    setSelected(next)
  }

  // The fix of the group in sight, until some are chosen: then the bar of the chosen acts.
  const fixing =
    group && group !== 'loved' && shown.length > 0 && chosen.length === 0 && (group !== 'broken' || !demo)
      ? group
      : null
  const ordering = sources.length > few && shown.length > 1
  // A group with nothing in it says nothing.
  const tiles = groups.filter((g) => care.groups[g.id] > 0 || group === g.id)
  const all = shown.length > 0 && shown.every((s) => selected.has(s.id))
  // On a phone the boxes to choose several sources show once the person asks to select (phone-look).
  const [picking, setPicking] = useState(false)
  const boxes = picking || selected.size > 0 ? '' : 'hidden'
  const select = (
    <Button
      variant="ghost"
      className="-me-3 min-h-11"
      onClick={() => {
        if (picking) setSelected(new Set())
        setPicking(!picking)
      }}
    >
      {picking ? words.doneSelecting : words.select}
    </Button>
  )
  return (
    <div className={current ? 'xl:grid xl:grid-cols-[minmax(0,1fr)_22rem] xl:items-start xl:gap-6' : ''}>
      <section aria-label={words.yourSources} className="flex min-w-0 flex-col gap-4">
        {sources.length > few && (
          <>
            <div className="flex items-center gap-1">
              <label className="search-box min-w-0 flex-1">
                <Icon name="search" size="sm" />
                <input
                  type="search"
                  value={q}
                  onChange={(e) => setQ(e.target.value)}
                  aria-label={words.searchSources(sources.length)}
                  placeholder={words.searchSources(sources.length)}
                />
              </label>
              {select}
            </div>
            <nav
              aria-label={words.folder}
              className="-mx-5 flex gap-1.5 overflow-x-auto px-5 pb-0.5 lg:mx-0 lg:flex-wrap lg:px-0"
            >
              <Pill
                on={folder === null && !group}
                n={sources.length}
                onClick={() => {
                  setFolder(null)
                  setGroup(null)
                }}
              >
                {words.careAll}
              </Pill>
              {folders.map(([f, n]) => (
                <Pill key={f || '-'} on={folder === f} n={n} onClick={() => setFolder(folder === f ? null : f)}>
                  {f || words.noFolder}
                </Pill>
              ))}
            </nav>
          </>
        )}
        {tiles.length > 0 && (
          <div
            role="group"
            aria-label={words.sources}
            className="-mx-5 flex gap-2 overflow-x-auto px-5 pb-0.5 lg:mx-0 lg:flex-wrap lg:px-0"
          >
            {tiles.map((g) => {
              const on = group === g.id
              return (
                <button
                  key={g.id}
                  type="button"
                  aria-pressed={on}
                  onClick={() => setGroup(on ? null : g.id)}
                  data-tip={words.careHint[g.id]}
                  className={`flex min-h-9 shrink-0 cursor-pointer items-center gap-2 rounded-full border py-1 ps-1 pe-3.5 text-body pointer-coarse:min-h-11 pointer-coarse:ps-2 ${on ? 'border-accent bg-accent-soft text-on-accent-soft' : 'border-default text-default hover:bg-hover'}`}
                >
                  <span className={`grid size-7 shrink-0 place-items-center rounded-full ${g.tone}`}>
                    <Icon name={g.icon} size="xs" />
                  </span>
                  {words.careName[g.id]}
                  <span className="text-muted tabular-nums">{care.groups[g.id]}</span>
                </button>
              )
            })}
          </div>
        )}
        {folder === '' && !group && folders.length > 1 && chosen.length === 0 && (
          <Folders words={words} known={proposed} busy={busy} onMove={(into, n) => void file(into, n)} />
        )}
        {chosen.length > 0 && (
          <Bulk
            words={words}
            demo={demo}
            busy={busy}
            chosen={chosen}
            folders={folders.map(([f]) => f).filter(Boolean)}
            fetching={fetching}
            onChange={(what, note) => void change([...selected], what, note)}
            onClear={() => setSelected(new Set())}
          />
        )}
        {sources.length <= few && <div className="-my-2 flex justify-end">{select}</div>}
        {(fixing || ordering) && (
          <div className="-mb-2 flex min-h-11 flex-wrap items-center gap-2">
            {fixing && (
              <Fix
                key={fixing}
                words={words}
                group={fixing}
                sources={shown}
                busy={busy}
                onChange={(what, note) =>
                  void change(
                    shown.map((s) => s.id),
                    what,
                    note,
                  )
                }
                onMended={(note) => {
                  onNote(note)
                  onChanged()
                }}
                onFail={onFail}
              />
            )}
            {ordering && (
              <span className="relative ms-auto -me-2 flex min-h-9 items-center gap-1 rounded-control px-2 text-meta text-muted hover:bg-hover hover:text-strong has-focus-visible:outline-2 has-focus-visible:outline-accent pointer-coarse:min-h-11">
                <Icon name="arrow-up-down" size="xs" />
                {words.tidy.orders[order]}
                <select
                  aria-label={words.tidy.order}
                  className="absolute inset-0 size-full cursor-pointer opacity-0"
                  value={order}
                  onChange={(e) => setOrder(e.target.value as Order)}
                >
                  {orders.map((o) => (
                    <option key={o} value={o}>
                      {words.tidy.orders[o]}
                    </option>
                  ))}
                </select>
              </span>
            )}
          </div>
        )}
        <div className="-mx-3">
          <label className={`flex items-center gap-3 px-3 py-2 text-meta text-muted ${boxes}`}>
            <input
              type="checkbox"
              className="size-4 accent-accent"
              checked={all}
              disabled={shown.length === 0}
              onChange={() => {
                const next = new Set(selected)
                for (const s of shown) {
                  if (all) next.delete(s.id)
                  else next.add(s.id)
                }
                setSelected(next)
              }}
            />
            {words.selectAll(shown.length)}
          </label>
          {shown.length === 0 && <p className="px-3 py-6 text-meta text-muted">{words.noSourceFound}</p>}
          <ul className="row-list flex flex-col">
            {shown.map((s) => (
              <li
                key={s.id}
                className={`flex items-center gap-3 rounded-card px-3 ${open === s.id ? 'bg-selected-row' : 'hover:bg-hover'}`}
              >
                <input
                  type="checkbox"
                  className={`size-4 shrink-0 accent-accent ${boxes}`}
                  aria-label={words.selectSource(s.name)}
                  checked={selected.has(s.id)}
                  onChange={() => toggle(s.id)}
                />
                <button
                  type="button"
                  aria-expanded={open === s.id}
                  onClick={() => setOpen(open === s.id ? null : s.id)}
                  className="flex min-w-0 flex-1 cursor-pointer items-center gap-3 py-3 text-left"
                >
                  <SourceAvatar name={s.name} />
                  <span className="flex min-w-0 flex-1 flex-col">
                    <span className="truncate text-body font-medium text-strong">{s.name}</span>
                    <span className="truncate text-meta text-muted">
                      {s.error ? (
                        <span className="text-danger">{`${words.sourceError}: ${whyOf(s, words)}`}</span>
                      ) : (
                        [s.folder || (folder === null && words.noFolder), siteOf(s.siteUrl || s.url)]
                          .filter(Boolean)
                          .join(' · ')
                      )}
                    </span>
                  </span>
                  <span className="hidden sm:block">
                    <Spark
                      weeks={s.weeks ?? []}
                      opened={s.openedWeeks ?? []}
                      label={words.lastWeekN(s.weeks?.at(-1) ?? 0)}
                    />
                  </span>
                  <span className="max-lg:hidden">
                    <Meter
                      opened={s.opened30 ?? 0}
                      articles={s.articles30 ?? 0}
                      label={words.openedOf(s.opened30 ?? 0, s.articles30 ?? 0)}
                    />
                  </span>
                  <Icon name="chevron-right" size="xs" className="text-faint" />
                </button>
              </li>
            ))}
          </ul>
        </div>
        <p className="max-w-[60ch] text-body text-muted max-lg:hidden">
          {words.sourcesSummary(care.all, care.folders, care.week.articles, care.week.opened, care.week.few)}
        </p>
      </section>
      {current && (
        <Card
          key={current.id}
          words={words}
          demo={demo}
          source={current}
          folders={folders.map(([f]) => f).filter(Boolean)}
          fetching={fetching}
          busy={busy}
          onChange={(what, note) => void change([current.id], what, note)}
          onChanged={onChanged}
          onFail={onFail}
          onClose={() => setOpen(null)}
          onOpenSource={onOpenSource}
          onChoosePart={onChoosePart}
        />
      )}
    </div>
  )
}

const inView = (el: HTMLElement | null) => el?.scrollIntoView?.({ block: 'nearest', inline: 'nearest' })

function Pill({ on, n, onClick, children }: { on: boolean; n: number; onClick: () => void; children: ReactNode }) {
  return (
    <button
      // The one chosen is in sight also when there are more than fit.
      ref={on ? inView : undefined}
      type="button"
      aria-pressed={on}
      onClick={onClick}
      className={`flex shrink-0 cursor-pointer min-h-9 items-center gap-1.5 rounded-full px-3.5 text-body pointer-coarse:min-h-11 ${on ? 'bg-accent text-on-accent' : 'bg-sunken text-default hover:bg-hover'}`}
    >
      {children}
      <span className={`tabular-nums ${on ? '' : 'text-muted'}`}>{n}</span>
    </button>
  )
}

/** One change to the sources chosen: a folder, their room in the five, how often, or unfollow. Brief, it has only what the
 * map of the sources offers. */
export function Bulk({
  words,
  demo,
  busy,
  chosen,
  folders,
  fetching,
  onChange,
  onClear,
  brief = false,
}: {
  words: Words
  demo: boolean
  busy: boolean
  brief?: boolean
  chosen: Source[]
  folders: string[]
  fetching: Fetching | null
  onChange: (what: SourcesChange, note: string) => void
  /** Lets go of them; absent for one that is looked at, not selected. */
  onClear?: () => void
}) {
  const [naming, setNaming] = useState(false)
  const [name, setName] = useState('')
  const [sure, setSure] = useState(false)
  const n = chosen.length
  const wide = brief ? 'min-w-28 flex-1' : 'min-w-36 flex-1 sm:w-auto sm:min-w-0 sm:flex-none'
  return (
    <div
      role="toolbar"
      aria-label={words.selectedN(n)}
      className={`flex flex-wrap items-center gap-2 ${onClear ? 'sticky top-2 z-10 rounded-card border border-accent bg-raised p-2 shadow-2' : ''}`}
    >
      {onClear && <span className="px-1 text-meta font-semibold text-strong">{words.selectedN(n)}</span>}
      {naming ? (
        <form
          className="flex items-center gap-1"
          onSubmit={(e) => {
            e.preventDefault()
            if (name.trim()) onChange({ folder: name.trim() }, words.changedN(n))
            setNaming(false)
          }}
        >
          <input
            className="ui-input w-40"
            value={name}
            onChange={(e) => setName(e.target.value)}
            aria-label={words.newFolderPrompt}
            placeholder={words.newFolderPrompt}
            autoFocus
          />
          <Button size="sm" type="submit">
            {words.save}
          </Button>
        </form>
      ) : (
        <Select
          aria-label={words.moveTo}
          className={wide}
          value=""
          disabled={busy}
          onChange={(e) => {
            const v = e.target.value
            if (v === '+') setNaming(true)
            else if (v !== '') onChange({ folder: v === '-' ? '' : v }, words.changedN(n))
          }}
        >
          <option value="">{words.moveTo}…</option>
          {folders.map((f) => (
            <option key={f} value={f}>
              {f}
            </option>
          ))}
          <option value="-">{words.noFolder}</option>
          <option value="+">{words.newFolderPrompt}…</option>
        </Select>
      )}
      <Select
        aria-label={words.roomInFive}
        className={wide}
        value=""
        disabled={busy}
        onChange={(e) => e.target.value !== '' && onChange({ weight: Number(e.target.value) }, words.changedN(n))}
      >
        <option value="">{words.roomInFive}…</option>
        {weights.map((w) => (
          <option key={w} value={w}>
            {words.weightName[w + 2]}
          </option>
        ))}
      </Select>
      {!demo && !brief && (
        <Select
          aria-label={words.wholeText}
          className={wide}
          value=""
          disabled={busy}
          onChange={(e) => e.target.value !== '' && onChange({ pages: e.target.value as Pages }, words.changedN(n))}
        >
          <option value="">{words.wholeText}…</option>
          {pagesWhen.map((w) => (
            <option key={w} value={w}>
              {words.wholeTextWhen[w]}
            </option>
          ))}
        </Select>
      )}
      {fetching && !demo && (
        <Select
          aria-label={words.checkEvery}
          className={wide}
          value=""
          disabled={busy}
          onChange={(e) => e.target.value !== '' && onChange({ every: Number(e.target.value) }, words.changedN(n))}
        >
          <option value="">{words.checkEvery}…</option>
          <option value={0}>{words.everyDefault(words.every(fetching.every))}</option>
          {fetching.choices.map((m) => (
            <option key={m} value={m}>
              {words.every(m)}
            </option>
          ))}
        </Select>
      )}
      {fetching?.proxy && !demo && (
        <Select
          aria-label={words.connection}
          className={wide}
          value=""
          disabled={busy}
          onChange={(e) => e.target.value !== '' && onChange({ proxy: e.target.value === 'proxy' }, words.changedN(n))}
        >
          <option value="">{words.connection}…</option>
          <option value="direct">{words.connectionDirect}</option>
          <option value="proxy">{words.connectionProxy}</option>
        </Select>
      )}
      {sure ? (
        <Button
          size="sm"
          variant="danger"
          disabled={busy}
          onClick={() => onChange({ unfollow: true }, words.unfollowedN(n))}
        >
          {onClear ? words.unfollowNSure(n) : words.unfollowSure}
        </Button>
      ) : (
        <Button size="sm" variant="ghost" className="text-danger" onClick={() => setSure(true)}>
          {onClear ? words.unfollowN(n) : words.unfollow}
        </Button>
      )}
      {onClear && (
        <Button size="sm" variant="ghost" className="ms-auto" onClick={onClear}>
          {words.clearSelection}
        </Button>
      )}
    </div>
  )
}

/** How often a page without a feed is asked at most, in minutes, unless the person chose for it (the server's PageEvery). */
const pageEvery = 180

/** Why a source could not be fetched, in the person's language where the app knows the reason. */
function whyOf(s: Source, words: Words): string {
  if (s.login === 'wanted' || s.login === 'refused') return words.loginWhy[s.login]
  const code = /^the server answered (\d{3})$/.exec(s.error ?? '')?.[1]
  if (code) return words.tidy.answered(code)
  return s.list && s.error?.includes('no longer on this page') ? words.listLost : (s.error ?? '')
}

/** One source explained: how it writes and how it is read, in a sentence and in eight weeks; what it can change. */
function Card({
  words,
  demo,
  source: s,
  folders,
  fetching,
  busy,
  onChange,
  onChanged,
  onFail,
  onClose,
  onOpenSource,
  onChoosePart,
}: {
  words: Words
  demo: boolean
  source: Source
  folders: string[]
  fetching: Fetching | null
  busy: boolean
  onChange: (what: SourcesChange, note: string) => void
  onChanged: Props['onChanged']
  onFail: (e: unknown) => void
  onClose: () => void
  onOpenSource?: (id: string) => void
  onChoosePart?: (s: Source) => void
}) {
  const [name, setName] = useState(s.name)
  const [folder, setFolder] = useState(s.folder)
  const [sure, setSure] = useState(false)
  const [working, setWorking] = useState(false)
  const [changingLogin, setChangingLogin] = useState(false)
  const locked = s.login === 'wanted' || s.login === 'refused'
  const week = s.weeks?.at(-1) ?? 0
  const n30 = s.articles30 ?? 0
  const o30 = s.opened30 ?? 0
  // The average of the eight weeks: one quiet week does not make a quiet source, and a few articles are not nothing.
  const written = (s.weeks ?? []).reduce((a, b) => a + b, 0)
  const avg = Math.round(written / Math.max(1, s.weeks?.length ?? 0))
  const story =
    (avg >= 14
      ? words.writesMuch(Math.round(avg / 7))
      : avg > 0
        ? words.writesWeek(avg)
        : written > 0
          ? words.writesFew(written)
          : words.writesNothing) +
    (n30 === 0 ? words.readNothing : o30 === 0 ? words.readNone(n30) : words.readSome(o30, n30))
  const advice = locked ? '' : words.careAdvice[s.care ?? 'none']

  async function work(job: () => Promise<{ sources: Source[] } | void>) {
    setWorking(true)
    try {
      const r = await job()
      onChanged(r && Array.isArray(r.sources) ? r : undefined)
    } catch (e) {
      onFail(e)
    } finally {
      setWorking(false)
    }
  }
  const row = 'flex flex-col gap-1.5 px-3 py-3'
  const label = 'text-meta font-medium text-strong'
  return (
    <aside
      aria-label={s.name}
      className="fixed inset-0 z-20 flex flex-col gap-5 overflow-y-auto bg-surface px-5 pt-4 pb-32 sm:inset-y-0 sm:start-auto sm:w-[26rem] sm:border-s sm:border-default sm:shadow-3 lg:pb-10 xl:sticky xl:top-4 xl:z-0 xl:w-auto xl:rounded-card xl:border xl:pt-5 xl:pb-5 xl:shadow-1"
    >
      <div className="flex items-center gap-3">
        <SourceAvatar name={s.name} size="lg" />
        <div className="flex min-w-0 flex-1 flex-col">
          <h2 className="truncate text-h2 text-strong">{s.name}</h2>
          {fetched(s) && (
            <a
              href={s.siteUrl || s.url}
              target="_blank"
              rel="noreferrer noopener"
              className="flex items-center gap-1 truncate text-meta text-muted hover:text-default"
            >
              {siteOf(s.siteUrl || s.url)}
              <Icon name="external-link" size="xs" />
            </a>
          )}
        </div>
        <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={words.close} onClick={onClose}>
          <Icon name="x" />
        </Button>
      </div>
      {s.error && <Notice tone="danger">{`${words.sourceError}: ${whyOf(s, words)}`}</Notice>}
      {locked && !demo && (
        <div className="rounded-card border border-default p-3">
          <LoginForm words={words} source={s} onSaved={onChanged} />
        </div>
      )}
      {s.watch ? (
        <div className="flex items-center gap-3 rounded-card bg-sunken p-3">
          <div className="flex min-w-0 flex-1 flex-col gap-1">
            <p className="text-meta text-muted">
              {partName(words, s.watch)} · {words.watching.now}
            </p>
            <p className="line-clamp-4 text-body font-medium break-words whitespace-pre-line text-strong">{s.says}</p>
          </div>
          {!demo && onChoosePart && (
            <Button size="sm" onClick={() => onChoosePart(s)}>
              {words.choosePart}
            </Button>
          )}
        </div>
      ) : (
        <p className="rounded-card bg-sunken p-3 text-meta text-default">
          <b className="text-strong">{words.inShort}: </b>
          {story} {advice}
        </p>
      )}
      {/* A few articles are said in the sentence above: a chart of them would be an empty one. */}
      {written >= few && (
        <div className="flex flex-col gap-2">
          <WeeksChart source={s} label={words.lastWeekN(week)} />
          <p className="text-hint text-muted">{words.weeksLegend}</p>
        </div>
      )}
      <div className="flex flex-col divide-y [&>*]:border-default rounded-card border border-default">
        <label className={row}>
          <span className={label}>{words.roomInFive}</span>
          <Select
            aria-label={words.roomInFive}
            value={s.weight ?? 0}
            disabled={busy}
            onChange={(e) => onChange({ weight: Number(e.target.value) }, words.changedN(1))}
          >
            {weights.map((w) => (
              <option key={w} value={w}>
                {words.weightName[w + 2]}
              </option>
            ))}
          </Select>
          <span className="text-hint text-muted">{words.roomHint}</span>
        </label>
        {!demo && fetched(s) && (
          <div className="flex items-center justify-between gap-3 px-3 py-3">
            <label htmlFor="card-notify" className={`${label} flex-1 cursor-pointer`}>
              {s.podcast ? words.notifyEpisodes : words.notifyArticles}
            </label>
            <Switch
              id="card-notify"
              checked={!!s.notify}
              disabled={busy}
              onChange={(on) => onChange({ notify: on }, on ? words.notifyNow(s.name) : words.notifyNoMore(s.name))}
              label={s.podcast ? words.notifyEpisodes : words.notifyArticles}
              hideLabel
            />
          </div>
        )}
        {!demo && fetched(s) && !s.watch && <Archive words={words} source={s} busy={busy} onChange={onChange} />}
        {!demo && s.url.startsWith('http') && !s.watch && (
          <label className={row}>
            <span className={label}>{words.wholeText}</span>
            <Select
              aria-label={words.wholeText}
              value={s.pages ?? 'opened'}
              disabled={busy}
              onChange={(e) => onChange({ pages: e.target.value as Pages }, words.changedN(1))}
            >
              {pagesWhen.map((w) => (
                <option key={w} value={w}>
                  {words.wholeTextWhen[w]}
                </option>
              ))}
            </Select>
          </label>
        )}
        {!demo && s.url.startsWith('http') && !s.watch && !s.podcast && (
          <TextService words={words} source={s} onSaved={onChanged} />
        )}
        {fetching && !demo && fetched(s) && (
          <label className={row}>
            <span className={label}>{words.checkEvery}</span>
            <Select
              aria-label={words.checkEvery}
              value={s.every}
              disabled={busy}
              onChange={(e) => onChange({ every: Number(e.target.value) }, words.changedN(1))}
            >
              <option value={0}>
                {(s.list || s.watch) && fetching.every < pageEvery
                  ? words.everyPage(words.every(pageEvery))
                  : words.everyDefault(words.every(fetching.every))}
              </option>
              {fetching.choices.map((m) => (
                <option key={m} value={m}>
                  {words.every(m)}
                </option>
              ))}
            </Select>
          </label>
        )}
        {fetching?.proxy && !demo && s.url.startsWith('http') && (
          <label className={row}>
            <span className={label}>{words.connection}</span>
            <Select
              aria-label={words.connection}
              value={s.proxy ? 'proxy' : 'direct'}
              disabled={busy}
              onChange={(e) => onChange({ proxy: e.target.value === 'proxy' }, words.changedN(1))}
            >
              <option value="direct">{words.connectionDirect}</option>
              <option value="proxy">{words.connectionProxy}</option>
            </Select>
          </label>
        )}
        {s.login === 'kept' && !demo && (
          <div className={row}>
            <div className="flex flex-wrap items-center gap-2">
              <span className={`${label} me-auto`}>{words.loginKept}</span>
              {!changingLogin && (
                <>
                  <Button size="sm" onClick={() => setChangingLogin(true)}>
                    {words.change}
                  </Button>
                  <Button
                    size="sm"
                    variant="ghost"
                    disabled={working}
                    onClick={() => void work(() => api.forgetLogin(s.id))}
                  >
                    {words.loginForget}
                  </Button>
                </>
              )}
            </div>
            {changingLogin && (
              <LoginForm
                words={words}
                source={s}
                onCancel={() => setChangingLogin(false)}
                onSaved={(r) => {
                  setChangingLogin(false)
                  onChanged(r)
                }}
              />
            )}
          </div>
        )}
        {s.list && !demo && onChoosePart && (
          <div className="flex items-center justify-between gap-3 px-3 py-3">
            <span className={label}>{words.pagePart}</span>
            <Button size="sm" onClick={() => onChoosePart(s)}>
              {words.choosePart}
            </Button>
          </div>
        )}
        <form
          className={row}
          onSubmit={(e) => {
            e.preventDefault()
            void work(() => api.renameSource(s.id, name.trim() || s.name, folder.trim()))
          }}
        >
          <label className="flex flex-col gap-1.5">
            <span className={label}>{words.nameLabel}</span>
            <input className="ui-input" value={name} onChange={(e) => setName(e.target.value)} />
          </label>
          <label className="mt-2 flex flex-col gap-1.5">
            <span className={label}>{words.folder}</span>
            <input
              className="ui-input"
              value={folder}
              onChange={(e) => setFolder(e.target.value)}
              list="card-folders"
            />
          </label>
          <datalist id="card-folders">
            {folders.map((f) => (
              <option key={f} value={f} />
            ))}
          </datalist>
          {(name !== s.name || folder !== s.folder) && (
            <Button size="sm" variant="primary" type="submit" className="mt-2 self-end" disabled={working}>
              {words.save}
            </Button>
          )}
        </form>
      </div>
      <div className="flex flex-wrap gap-2">
        <a
          className="ui-btn ui-btn--secondary ui-btn--sm"
          href={`/?source=${encodeURIComponent(s.id)}`}
          onClick={(e) => {
            e.preventDefault()
            if (onOpenSource) return onOpenSource(s.id)
            history.pushState(null, '', `/?source=${encodeURIComponent(s.id)}`)
            dispatchEvent(new PopStateEvent('popstate'))
          }}
        >
          <Icon name="list" size="sm" />
          {words.itsArticles}
        </a>
        <Button size="sm" disabled={working} onClick={() => void work(async () => await api.refreshSource(s.id))}>
          <Icon name="rotate-ccw" size="sm" />
          {words.refresh}
        </Button>
        {sure ? (
          <Button
            size="sm"
            variant="danger"
            className="ms-auto"
            disabled={busy}
            onClick={() => onChange({ unfollow: true }, words.unfollowedN(1))}
          >
            {words.unfollowSure}
          </Button>
        ) : (
          <Button size="sm" variant="ghost" className="ms-auto text-danger" onClick={() => setSure(true)}>
            {words.unfollow}
          </Button>
        )}
      </div>
    </aside>
  )
}
