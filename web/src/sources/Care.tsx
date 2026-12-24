import { useMemo, useState, type ReactNode } from 'react'
import {
  api,
  type Care as CareGroup,
  type CareSummary,
  type Fetching,
  type Pages,
  type Source,
  type SourcesChange,
} from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon, Notice, Select, type IconName } from '../ui'
import { LoginForm } from './Login'
import { Meter, SourceAvatar, siteOf, Spark, WeeksChart } from './parts'

const groups: { id: CareGroup; icon: IconName; tone: string }[] = [
  { id: 'broken', icon: 'rotate-ccw', tone: 'bg-danger-soft text-on-danger-soft' },
  { id: 'never', icon: 'eye', tone: 'bg-warning-soft text-on-warning-soft' },
  { id: 'quiet', icon: 'moon', tone: 'bg-sunken text-muted' },
  { id: 'loved', icon: 'heart', tone: 'bg-success-soft text-on-success-soft' },
]
const pagesWhen: Pages[] = ['opened', 'always', 'never']
const weights = [-2, -1, 0, 1, 2]
/** Up to this many sources are seen whole: no search, no folders to filter by, no empty groups. */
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
  onAdd: () => void
  /** Chooses again which links of a page without a feed are its articles. */
  onChoosePart?: (s: Source) => void
  /** The source whose card is open at first (the workbench). */
  opened?: string
  /** The care group to show first. */
  shows?: CareGroup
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
  onAdd,
  onChoosePart,
  opened,
  shows,
  onOpenSource,
}: Props) {
  const [q, setQ] = useState('')
  const [group, setGroup] = useState<CareGroup | null>(shows ?? null)
  const [folder, setFolder] = useState<string | null>(null)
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
    // Folders in order, the sources without one last.
    return list.sort((a, b) => Number(a.folder === '') - Number(b.folder === ''))
  }, [sources, q, group, folder])
  const current = sources.find((s) => s.id === open) ?? null
  const chosen = sources.filter((s) => selected.has(s.id))

  async function change(ids: string[], what: SourcesChange, note: string) {
    setBusy(true)
    try {
      const r = await api.changeSources(ids, what)
      onChanged(r)
      onNote(note)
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
  function toggle(id: string) {
    const next = new Set(selected)
    if (next.has(id)) next.delete(id)
    else next.add(id)
    setSelected(next)
  }

  // With few sources a group with nothing in it says nothing.
  const tiles = groups.filter((g) => sources.length > few || care.groups[g.id] > 0 || group === g.id)
  const all = shown.length > 0 && shown.every((s) => selected.has(s.id))
  // On a phone the boxes to choose several sources show once the person asks to select (phone-look).
  const [picking, setPicking] = useState(false)
  const boxes = picking || selected.size > 0 ? '' : 'max-lg:hidden'
  return (
    <div className={current ? 'xl:grid xl:grid-cols-[minmax(0,1fr)_22rem] xl:items-start xl:gap-6' : ''}>
      <section aria-label={words.yourSources} className="flex min-w-0 flex-col gap-4">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
          <p className="max-w-[60ch] text-body text-default">
            {words.sourcesSummary(care.all, care.folders, care.week.articles, care.week.opened, care.week.few)}
          </p>
          <Button variant="primary" className="shrink-0 self-start" onClick={onAdd}>
            <Icon name="plus" />
            {words.addSource}
          </Button>
        </div>
        <div className="grid grid-cols-2 gap-2 lg:grid-cols-4">
          {tiles.map((g) => {
            const on = group === g.id
            return (
              <button
                key={g.id}
                type="button"
                aria-pressed={on}
                onClick={() => setGroup(on ? null : g.id)}
                className={`flex cursor-pointer items-start gap-3 rounded-card border p-3 text-left max-lg:rounded-phone-card max-lg:border-transparent ${on ? 'border-accent bg-selected-row max-lg:border-accent' : 'border-default bg-surface hover:bg-hover'} ${on || care.groups[g.id] > 0 ? '' : 'max-lg:hidden'}`}
              >
                <span className="flex w-full flex-col gap-1.5">
                  <span className="flex items-center justify-between">
                    <span className="text-h2 leading-none text-strong tabular-nums">{care.groups[g.id]}</span>
                    <span className={`grid size-7 shrink-0 place-items-center rounded-full ${g.tone}`}>
                      <Icon name={g.icon} size="xs" />
                    </span>
                  </span>
                  <span className="text-meta font-medium text-strong">{words.careName[g.id]}</span>
                  <span className="text-hint text-muted">{words.careHint[g.id]}</span>
                </span>
              </button>
            )
          })}
        </div>
        {sources.length > few && (
          <>
            <label className="flex items-center gap-2 rounded-control bg-sunken px-3 py-2 max-lg:min-h-11 max-lg:rounded-xl max-lg:bg-surface">
              <Icon name="search" size="sm" className="text-muted" />
              <input
                type="search"
                value={q}
                onChange={(e) => setQ(e.target.value)}
                aria-label={words.searchSources(sources.length)}
                placeholder={words.searchSources(sources.length)}
                className="min-w-0 flex-1 bg-transparent text-body text-default outline-none placeholder:text-faint"
              />
            </label>
            <nav
              aria-label={words.folder}
              className="-mx-4 flex gap-1.5 overflow-x-auto px-4 pb-0.5 lg:mx-0 lg:flex-wrap lg:px-0"
            >
              <Pill on={folder === null} n={sources.length} onClick={() => setFolder(null)}>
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
        <div className="-mb-2 flex justify-end lg:hidden">
          <Button
            variant="ghost"
            size="sm"
            onClick={() => {
              if (picking) setSelected(new Set())
              setPicking(!picking)
            }}
          >
            {picking ? words.doneSelecting : words.select}
          </Button>
        </div>
        <div className="overflow-hidden rounded-card border border-default bg-surface max-lg:-mx-2 max-lg:rounded-phone-card max-lg:border-0">
          <label className={`flex items-center gap-3 border-b border-default px-3 py-2 text-meta text-muted ${boxes}`}>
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
          <ul className="flex flex-col divide-y [&>*]:border-default max-lg:[&>*]:border-soft">
            {shown.map((s) => (
              <li
                key={s.id}
                className={`flex items-center gap-3 px-3 max-lg:px-4 ${open === s.id ? 'bg-selected-row' : 'hover:bg-hover'}`}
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
                  className="flex min-w-0 flex-1 cursor-pointer items-center gap-3 py-2.5 text-left"
                >
                  <SourceAvatar name={s.name} />
                  <span className="flex min-w-0 flex-1 flex-col">
                    <span className="truncate text-body font-medium text-strong">{s.name}</span>
                    <span className="truncate text-meta text-muted">
                      {s.error ? (
                        <span className="text-danger">{`${words.sourceError}: ${whyOf(s, words)}`}</span>
                      ) : (
                        `${s.folder || words.noFolder} · ${siteOf(s.siteUrl || s.url)}`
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

function Pill({ on, n, onClick, children }: { on: boolean; n: number; onClick: () => void; children: ReactNode }) {
  return (
    <button
      type="button"
      aria-pressed={on}
      onClick={onClick}
      className={`flex shrink-0 cursor-pointer items-center gap-1.5 rounded-full px-3 py-1 text-meta ${on ? 'bg-accent text-on-accent' : 'border border-default bg-surface text-default hover:bg-hover'}`}
    >
      {children}
      <span className={`tabular-nums ${on ? '' : 'text-muted'}`}>{n}</span>
    </button>
  )
}

/** One change to the sources chosen: a folder, their room in the five, how often, or unfollow. */
function Bulk({
  words,
  demo,
  busy,
  chosen,
  folders,
  fetching,
  onChange,
  onClear,
}: {
  words: Words
  demo: boolean
  busy: boolean
  chosen: Source[]
  folders: string[]
  fetching: Fetching | null
  onChange: (what: SourcesChange, note: string) => void
  onClear: () => void
}) {
  const [naming, setNaming] = useState(false)
  const [name, setName] = useState('')
  const [sure, setSure] = useState(false)
  const n = chosen.length
  return (
    <div
      role="toolbar"
      aria-label={words.selectedN(n)}
      className="sticky top-2 z-10 flex flex-wrap items-center gap-2 rounded-card border border-accent bg-raised p-2 shadow-2"
    >
      <span className="px-1 text-meta font-semibold text-strong">{words.selectedN(n)}</span>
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
          className="min-w-36 flex-1 sm:w-auto sm:min-w-0 sm:flex-none"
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
        className="min-w-36 flex-1 sm:w-auto sm:min-w-0 sm:flex-none"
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
      {!demo && (
        <Select
          aria-label={words.wholeText}
          className="min-w-36 flex-1 sm:w-auto sm:min-w-0 sm:flex-none"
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
          className="min-w-36 flex-1 sm:w-auto sm:min-w-0 sm:flex-none"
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
          className="min-w-36 flex-1 sm:w-auto sm:min-w-0 sm:flex-none"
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
          {words.unfollowNSure(n)}
        </Button>
      ) : (
        <Button size="sm" variant="ghost" className="text-danger" onClick={() => setSure(true)}>
          {words.unfollowN(n)}
        </Button>
      )}
      <Button size="sm" variant="ghost" className="ms-auto" onClick={onClear}>
        {words.clearSelection}
      </Button>
    </div>
  )
}

/** How often a page without a feed is asked at most, in minutes, unless the person chose for it (the server's PageEvery). */
const pageEvery = 180

/** Why a source could not be fetched, in the person's language where the app knows the reason. */
function whyOf(s: Source, words: Words): string {
  if (s.login === 'wanted' || s.login === 'refused') return words.loginWhy[s.login]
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
      className="fixed inset-0 z-20 flex flex-col gap-5 overflow-y-auto bg-surface px-5 pt-4 pb-10 sm:inset-y-0 sm:start-auto sm:w-[26rem] sm:border-s sm:border-default sm:shadow-3 xl:sticky xl:top-4 xl:z-0 xl:w-auto xl:rounded-card xl:border xl:pt-5 xl:pb-5 xl:shadow-1"
    >
      <div className="flex items-center gap-3">
        <SourceAvatar name={s.name} size="lg" />
        <div className="flex min-w-0 flex-1 flex-col">
          <h2 className="truncate text-h2 text-strong">{s.name}</h2>
          {s.url !== 'saved:' && (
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
      <p className="rounded-card bg-sunken p-3 text-meta text-default">
        <b className="text-strong">{words.inShort}: </b>
        {story} {advice}
      </p>
      <div className="flex flex-col gap-2">
        {(s.weeks ?? []).some(Boolean) ? (
          <WeeksChart source={s} label={words.lastWeekN(week)} />
        ) : (
          <p className="rounded-card border border-dashed border-default p-4 text-center text-meta text-muted">
            {words.nothingInWeeks}
          </p>
        )}
        <p className="text-hint text-muted">{words.weeksLegend}</p>
      </div>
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
        {!demo && s.url.startsWith('http') && (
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
        {fetching && !demo && s.url !== 'saved:' && (
          <label className={row}>
            <span className={label}>{words.checkEvery}</span>
            <Select
              aria-label={words.checkEvery}
              value={s.every}
              disabled={busy}
              onChange={(e) => onChange({ every: Number(e.target.value) }, words.changedN(1))}
            >
              <option value={0}>
                {s.list && fetching.every < pageEvery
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
