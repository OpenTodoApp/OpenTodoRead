import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import type { Galaxy, GalaxyStar, Item, Source, SourcesChange, Worlds } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { MenuButton } from '../reader/MenuButton'
import { SelectionBar, type Bulk } from '../reader/SelectionBar'
import { Bulk as SourcesBar } from '../sources/Care'
import { Button, Icon, Notice, SegmentedControl, type IconName } from '../ui'
import { decidable, itemOf, LOOKED, MANY } from './entries'
import { ByControl, GroupList, GroupPanel, Section, StarPanel, Stars } from './GalaxyPanel'
import { colours, groupsOf, isOf, isShown, isUnread, type By, type Group, type Shown } from './sky'
import { SkyCanvas, type SkyHandle, type Universe } from './SkyCanvas'
import { SkySheet, type Detent } from './SkySheet'
import { edgesOf, universeOf, worldGroups } from './worlds'
import { WorldList, WorldPanel } from './WorldsPanel'

/** What the person looks at on the map: what the stars are coloured by, the chosen group, and the articles they came by,
 * the one they are on last. */
export type Chosen = { by: By; group: string | null; trail: number[] }
export const nothingChosen: Chosen = { by: 'theme', group: null, trail: [] }

/** How much of the way the person came is remembered. */
const TRAIL = 12

/** The galaxy: the map, and beside it (over its foot on a phone) what is chosen on it: the groups, one group, one article,
 * what a search found or what is selected. Everything on the map can be reached and done from there too. */
export function GalaxyView({
  words,
  lang,
  galaxy: articles,
  worlds,
  sources = [],
  chosen,
  arriving = false,
  onChosen,
  query,
  onQuery,
  found: lit,
  known,
  close,
  collections,
  demo = false,
  undo,
  problem,
  picking,
  onPicking,
  onLook,
  onOpen,
  onList,
  onChange,
  onCopy,
  onProblem,
  onSources,
  onSubject,
  onStart,
  onMenu,
  selecting,
}: {
  words: Words
  lang: string
  galaxy: Galaxy
  /** The map of the sources, once it is asked for and here. */
  worlds?: Worlds
  /** The sources followed, as their page knows them. */
  sources?: Source[]
  chosen: Chosen
  /** The map goes to what is chosen: the person comes from there. */
  arriving?: boolean
  onChosen: (c: Chosen) => void
  query: string
  onQuery: (q: string) => void
  /** The stars a search found, best first; null when nothing is searched. */
  found: number[] | null
  /** What is known of the articles that were looked at. */
  known: Map<number, Item>
  /** What is close to the chosen collection. */
  close: GalaxyStar[]
  /** All of the person's collections. */
  collections: string[]
  demo?: boolean
  /** What was just done, and how to have it back. */
  undo?: { text: string; back?: () => void }
  /** Why the last change was not made. */
  problem: string
  /** Those selected, while the person selects. */
  picking: ReadonlySet<number> | null
  onPicking: (ids: ReadonlySet<number> | null) => void
  /** Asks for more of some articles. */
  onLook: (ids: number[]) => void
  onOpen: (s: GalaxyStar) => void
  /** Opens the list of a source or a collection. */
  onList: (by: 'collection' | 'source', id: string) => void
  onChange: (ids: number[], bulk: Bulk) => Promise<boolean>
  /** The copy in the memory of an article changed. */
  onCopy: (id: number, to: Partial<Item>) => void
  onProblem: (problem: string) => void
  /** Makes one change to some sources: says whether it was done. */
  onSources?: (ids: string[], what: SourcesChange, note: string) => Promise<boolean>
  /** Searches the web for sources on a subject; absent on the demo. */
  onSubject?: (about: string) => void
  /** Opens Read's own selection on a subject. */
  onStart?: (id: string) => void
  onMenu: () => void
  /** The sources selected at first, in the workbench. */
  selecting?: string[]
}) {
  const w = words.galaxy
  const { by, trail } = chosen
  const [shown, setShown] = useState<Shown>('all')
  const [drawing, setDrawing] = useState(false)
  const [busy, setBusy] = useState(false)
  const [detent, setDetent] = useState<Detent>(arriving ? 'half' : 'low')
  const [covered, setCovered] = useState(0)
  const sky = useRef<SkyHandle>(null)
  // By source, each star is in the world of its own.
  const here = by === 'source' && worlds?.state === 'ready' ? worlds : undefined
  const galaxy = useMemo(() => (here ? universeOf(articles, here) : articles), [articles, here])
  const byId = useMemo(() => new Map(galaxy.stars.map((s) => [s.id, s])), [galaxy])
  // The sources keep the colours of the themes: a world shows what it writes about.
  const kind = by === 'source' ? 'theme' : by
  const coloured = useMemo(() => groupsOf(articles, kind), [articles, kind])
  const hues = useMemo(() => colours(articles, kind, coloured), [articles, kind, coloured])
  const themeHues = useMemo(() => new Map(by === 'source' ? coloured.map((g) => [+g.id, g.hue]) : []), [by, coloured])
  const groups = useMemo(
    () => (by !== 'source' ? coloured : here ? worldGroups(galaxy, here, themeHues) : []),
    [by, coloured, here, galaxy, themeHues],
  )
  const world = here?.sources.find((s) => s.id === chosen.group)
  const [held, setHeld] = useState<ReadonlySet<string> | null>(selecting ? new Set(selecting) : null)
  const free = useMemo((): Group => {
    const some = by === 'collection' ? galaxy.stars.filter((s) => isOf(s, by, '')) : []
    return {
      id: '',
      name: w.free,
      hue: 'slate',
      articles: some.length,
      unread: some.filter(isUnread).length,
      kept: some.filter((s) => s.kept).length,
      inside: [],
    }
  }, [galaxy, by, w.free])

  const parent = groups.find((g) => g.id === chosen.group || g.inside.some((i) => i.id === chosen.group))
  const group =
    chosen.group === null
      ? undefined
      : chosen.group === '' && by === 'collection'
        ? free
        : parent?.id === chosen.group
          ? parent
          : parent?.inside.find((i) => i.id === chosen.group)
  const star = byId.get(trail.at(-1) ?? 0)
  const foundSet = useMemo(() => lit && new Set(lit), [lit])
  const on = useCallback(
    (s: GalaxyStar) =>
      isShown(s, shown) &&
      (!foundSet || foundSet.has(s.id)) &&
      (group === undefined || !!foundSet || isOf(s, by, group.id) || !!world?.like.some((l) => l.id === s.sourceId)),
    [shown, foundSet, group, by, world],
  )
  const hints = useMemo(
    () => new Set(group && !star ? close.filter((s) => shown === 'all' || on(s)).map((s) => s.id) : []),
    [close, group, star, shown, on],
  )
  const pictures = useMemo(
    () => new Map([...known].flatMap(([id, i]) => (i.picture ? [[id, i.picture] as const] : []))),
    [known],
  )
  const near = useMemo(
    () => (star ? star.near.map((id) => byId.get(id)).filter((s) => s !== undefined) : []),
    [star, byId],
  )

  const look = useCallback((ids: number[]) => onLook(ids.filter((id) => id > 0).slice(0, LOOKED)), [onLook])
  useEffect(() => {
    if (star) look([star.id, ...star.near])
  }, [star, look])

  /** The map goes to a source and those like it. */
  function flyToWorld(id: string) {
    const one = here?.sources.find((s) => s.id === id)
    if (one)
      sky.current?.flyTo(
        edgesOf([one, ...one.like.map((l) => here!.sources.find((s) => s.id === l.id)).filter((s) => s !== undefined)]),
      )
  }
  /** Selects sources; those named in the panel are looked at too. */
  function hold(ids: string[], toggle = false, fly = false) {
    const next = new Set(held)
    for (const id of ids)
      if (toggle && next.has(id)) next.delete(id)
      else next.add(id)
    setHeld(next)
    if (fly) sky.current?.flyTo(edgesOf(here?.sources.filter((s) => next.has(s.id)) ?? []))
  }
  async function changeSources(ids: string[], what: SourcesChange, note: string) {
    if (!onSources) return
    setBusy(true)
    const done = await onSources(ids, what, note)
    setBusy(false)
    if (done && held) end()
    if (done && 'unfollow' in what) onChosen({ by, group: null, trail: [] })
  }

  function chooseBy(next: By) {
    end()
    onChosen({ by: next, group: null, trail: [] })
  }
  function chooseGroup(id: string | null) {
    onChosen({ by, group: id, trail: [] })
    if (id === null || id === '') return sky.current?.whole()
    if (detent === 'low') setDetent('half')
    if (here) return flyToWorld(id)
    sky.current?.flyTo(galaxy.stars.filter((s) => isOf(s, by, id)))
  }
  /** One of the stars close to the last goes on with the way; any other begins a new one. */
  function chooseStar(id: number | null, onward = false) {
    if (id === null) return trail.length && onChosen({ ...chosen, trail: [] })
    if (id === star?.id) return
    const on = onward || star?.near.includes(id)
    onChosen({ ...chosen, trail: on ? [...trail, id].slice(-TRAIL) : [id] })
    if (detent === 'low') setDetent('half')
  }
  /** The map goes to a star and its closest ones. */
  function flyTo(s: GalaxyStar) {
    sky.current?.flyTo([s, ...s.near.map((id) => byId.get(id)).filter((n) => n !== undefined)])
  }
  function goTo(s: GalaxyStar) {
    chooseStar(s.id, !!star)
    flyTo(s)
  }
  function back() {
    if (picking || held) return end()
    if (star) {
      const before = byId.get(trail.at(-2) ?? 0)
      onChosen({ ...chosen, trail: trail.slice(0, -1) })
      if (before) flyTo(before)
      return
    }
    if (foundSet) return onQuery('')
    if (group) chooseGroup(parent && parent !== group ? parent.id : null)
  }

  function pick(ids: number[], toggle = false) {
    const next = new Set(picking)
    for (const id of ids)
      if (toggle && next.has(id)) next.delete(id)
      else if (id > 0 && next.size < MANY) next.add(id)
    onPicking(next)
  }
  function draw() {
    if (drawing) return setDrawing(false)
    setDrawing(true)
    setDetent('low')
    onChosen({ ...chosen, trail: [] })
    if (here) setHeld(held ?? new Set())
    else if (!picking) onPicking(new Set())
  }
  function end() {
    setDrawing(false)
    setHeld(null)
    onPicking(null)
  }
  async function decide(bulk: Bulk) {
    setBusy(true)
    const done = await onChange([...picking!], bulk)
    setBusy(false)
    if (done) end()
    return done
  }

  // The worlds come after the page: one that it was opened for is gone to then.
  const arrived = useRef(!arriving || by !== 'source')
  useEffect(() => {
    if (!here || arrived.current) return
    arrived.current = true
    if (chosen.group) flyToWorld(chosen.group)
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [here])
  useEffect(() => {
    if (!arriving) return
    if (star) flyTo(star)
    else if (group) sky.current?.flyTo(galaxy.stars.filter((s) => isOf(s, by, group.id)))
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  // The map goes to what a search found.
  useEffect(() => {
    if (!lit) return
    const stars = lit.map((id) => byId.get(id)).filter((s) => s !== undefined)
    if (stars.length > 0) sky.current?.flyTo(stars)
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [lit])

  const universe = useMemo(
    (): Universe | undefined =>
      here && {
        worlds: here.sources,
        far: here.far,
        picked: held,
        onFar: (id) => onStart?.(id),
        onDrawn: (ids) => hold(ids),
      },
    // oxlint-disable-next-line react-hooks/exhaustive-deps
    [here, held, onStart],
  )
  const control = <ByControl words={words} by={by} onBy={chooseBy} />
  const folders = [...new Set(sources.map((s) => s.folder))].filter(Boolean).sort((a, b) => a.localeCompare(b))
  const bar = (ids: ReadonlySet<string>, onClear?: () => void) => {
    const some = sources.filter((s) => ids.has(s.id))
    if (some.length === 0) return null
    return (
      <SourcesBar
        words={words}
        demo={demo}
        brief
        busy={busy}
        chosen={some}
        folders={folders}
        fetching={null}
        onChange={(what, note) => void changeSources([...ids], what, note)}
        onClear={onClear}
      />
    )
  }

  const shared = {
    words,
    lang,
    hues,
    picked: picking,
    onPick: (s: GalaxyStar) => pick([s.id], true),
    onGo: goTo,
    onOver: (id: number | null) => sky.current?.over(id),
  }
  const found = lit?.map((id) => byId.get(id)).filter((s): s is GalaxyStar => !!s && isShown(s, shown))
  const some = picking ? [...picking].map((id) => byId.get(id)).filter((s) => s !== undefined) : []

  let panel: ReactNode
  let top: string
  if (picking && some.length > 0) {
    top = 'picking'
    panel = (
      <Section>
        <Stars {...shared} stars={some} />
      </Section>
    )
  } else if (star) {
    top = `star ${star.id}`
    panel = (
      <StarPanel
        key={star.id}
        {...shared}
        star={star}
        item={known.get(star.id)}
        near={near}
        collections={collections}
        demo={demo}
        onBack={back}
        onOpen={() => onOpen(star)}
        onChange={onChange}
        onCopy={(to) => onCopy(star.id, to)}
        onProblem={onProblem}
      />
    )
  } else if (found) {
    top = 'found'
    panel = (
      <Section
        title={w.found(found.length)}
        action={
          found.some(decidable) &&
          !picking && (
            <Button variant="link" size="sm" className="max-lg:min-h-11" onClick={() => pick(found.map((s) => s.id))}>
              {words.many.all}
            </Button>
          )
        }
      >
        <Stars {...shared} stars={found} />
      </Section>
    )
  } else if (here && world && group && !held?.size) {
    top = `source ${world.id}`
    panel = (
      <WorldPanel
        key={top}
        {...shared}
        world={world}
        worlds={here}
        group={group as Group}
        galaxy={galaxy}
        shown={shown}
        themeHues={themeHues}
        tools={bar(new Set([world.id]))}
        onBack={back}
        onWorld={chooseGroup}
        onTheme={(id) => onChosen({ by: 'theme', group: `${id}`, trail: [] })}
        onChange={onChange}
        onList={() => onList('source', world.id)}
      />
    )
  } else if (by === 'source') {
    top = by
    panel = here ? (
      <WorldList
        words={words}
        lang={lang}
        control={control}
        worlds={here}
        groups={groups}
        picked={held?.size ? held : undefined}
        shown={shown}
        onWorld={chooseGroup}
        onPick={(ids) => hold(ids, false, true)}
        onFar={(id) => onStart?.(id)}
        onSubject={onSubject}
      />
    ) : (
      control
    )
  } else if (group) {
    top = `${by} ${group.id}`
    const list = by === 'collection' && group.id !== '' ? { by, id: group.id } : undefined
    panel = (
      <GroupPanel
        key={top}
        {...shared}
        by={by}
        group={group}
        galaxy={galaxy}
        shown={shown}
        close={by === 'collection' ? close : []}
        onBack={back}
        onGroup={chooseGroup}
        onPickAll={pick}
        onChange={onChange}
        onList={list ? () => onList(list.by, list.id) : undefined}
      />
    )
  } else {
    top = by
    panel = (
      <GroupList
        words={words}
        lang={lang}
        by={by}
        control={control}
        groups={groups}
        free={free}
        shown={shown}
        onGroup={chooseGroup}
        onDraw={draw}
      />
    )
  }

  // A row that is gone does not say that the pointer left it.
  useEffect(() => sky.current?.over(null), [top])

  return (
    <main
      aria-label={w.title}
      className="flex min-w-0 flex-1 flex-col bg-surface max-lg:mb-[calc(-6.5rem-env(safe-area-inset-bottom))] max-lg:h-[calc(100dvh-var(--player-room,0px))] lg:min-h-0"
    >
      <header className="flex flex-wrap items-center gap-x-1 gap-y-3 px-5 pt-[calc(1.5rem+env(safe-area-inset-top))] pb-3 lg:px-(--page-side) lg:pt-14 lg:pb-5">
        <h1 className="page-title">{w.title}</h1>
        <HelpLink words={words} page="galaxy" topic={w.title} className="me-auto" />
        <label className="search-box max-lg:order-1 max-lg:w-full lg:me-2 lg:w-60">
          <Icon name="search" size="sm" />
          <input
            type="search"
            aria-label={w.search}
            placeholder={words.search}
            value={query}
            maxLength={200}
            onChange={(e) => onQuery(e.target.value)}
            onKeyDown={(e) => e.key === 'Escape' && onQuery('')}
          />
        </label>
        <MenuButton words={words} onMenu={onMenu} />
        <Filter className="max-lg:hidden" words={words} value={shown} onChange={setShown} />
      </header>
      <div className="relative flex min-h-0 flex-1 border-soft max-lg:flex-col lg:border-t">
        <div className="relative min-h-0 min-w-0 flex-1 border-soft max-lg:border-t">
          <SkyCanvas
            ref={sky}
            galaxy={galaxy}
            universe={universe}
            hues={hues}
            groups={groups}
            group={foundSet ? null : (group?.id ?? null)}
            on={on}
            quiet={shown !== 'all' || !!foundSet || !!group}
            best={lit}
            star={star?.id ?? null}
            trail={trail}
            picked={picking}
            hints={hints}
            drawing={drawing}
            pictures={pictures}
            covered={covered}
            label={here ? w.worlds.sky : w.sky}
            onStar={(id) => {
              if (picking) return id !== null && pick([id], true)
              chooseStar(id)
            }}
            onGroup={(id) => (held ? hold([id], true) : chooseGroup(id))}
            onDrawn={(ids) => pick(ids)}
            onOpen={(id) => byId.has(id) && onOpen(byId.get(id)!)}
            onBack={back}
            onLook={look}
          />
          <Filter
            className="absolute top-3 left-3 shadow-2 *:min-h-10 lg:hidden"
            words={words}
            value={shown}
            onChange={setShown}
          />
          <div className="absolute right-3 flex flex-col overflow-hidden rounded-control border border-default bg-surface shadow-2 max-lg:top-3 lg:bottom-3">
            <Tool name="lasso" label={here ? w.worlds.draw : w.draw} on={drawing} onClick={draw} />
            <Tool className="max-lg:hidden" name="plus" label={w.zoomIn} onClick={() => sky.current?.zoom(1.8)} />
            <Tool className="max-lg:hidden" name="minus" label={w.zoomOut} onClick={() => sky.current?.zoom(1 / 1.8)} />
            <Tool name="maximize" label={w.whole} onClick={() => sky.current?.whole()} />
          </div>
          {here && held && held.size > 0 && (
            <div className="absolute inset-x-3 bottom-3 z-bar lg:right-16 lg:mx-auto lg:max-w-2xl">
              {bar(held, end)}
            </div>
          )}
          {picking && (
            <div className="lg:absolute lg:inset-x-16 lg:bottom-0 lg:mx-auto lg:max-w-3xl lg:[&_.bar-fade]:hidden">
              <SelectionBar
                words={words}
                lang={lang}
                ids={picking}
                items={some.map((s) => itemOf(s, known.get(s.id)))}
                collections={collections}
                sources={[]}
                busy={busy}
                problem={problem}
                onAll={() => pick(galaxy.stars.filter((s) => decidable(s) && on(s)).map((s) => s.id))}
                onDo={decide}
                onDone={end}
              />
            </div>
          )}
        </div>
        <SkySheet label={w.side} grip={w.grip} at={detent} onAt={setDetent} onCovered={setCovered} top={top}>
          {panel}
        </SkySheet>
        {undo && (
          <div className="absolute bottom-3 left-3 z-bar w-80 max-lg:w-auto max-lg:fixed max-lg:inset-x-3 max-lg:bottom-[calc(6rem+var(--player-room,0px)+env(safe-area-inset-bottom))] max-lg:max-w-none">
            <Notice
              tone="success"
              action={
                undo.back && (
                  <Button variant="link" size="sm" onClick={undo.back}>
                    {words.undo}
                  </Button>
                )
              }
            >
              {undo.text}
            </Notice>
          </div>
        )}
      </div>
    </main>
  )
}

function Filter({
  words,
  value,
  onChange,
  className,
}: {
  words: Words
  value: Shown
  onChange: (s: Shown) => void
  className: string
}) {
  const w = words.galaxy
  return (
    <SegmentedControl
      label={w.show}
      className={className}
      value={value}
      onChange={onChange}
      options={(['all', 'unread', 'kept'] as const).map((id) => ({ id, label: w.shown[id] }))}
    />
  )
}

function Tool({
  name,
  label,
  on,
  onClick,
  className = '',
}: {
  name: IconName
  label: string
  /** For one that is on or off. */
  on?: boolean
  onClick: () => void
  className?: string
}) {
  return (
    <button
      type="button"
      aria-label={label}
      aria-pressed={on}
      data-tip={label}
      onClick={onClick}
      className={`flex size-9 cursor-pointer items-center justify-center max-lg:size-11 ${on ? 'bg-accent text-on-accent' : 'text-muted hover:bg-hover hover:text-strong'} ${className}`}
    >
      <Icon name={name} />
    </button>
  )
}
