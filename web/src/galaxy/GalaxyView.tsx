import { MenuButton } from '../reader/MenuButton'
import { useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import type { Galaxy, GalaxyStar, GalaxyTheme } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Button, Icon, Notice, SegmentedControl, type IconName } from '../ui'
import { growing, huesOf, isShown, middles, nameOf, type Shown, type StarHue } from './sky'
import { SkyCanvas, type SkyHandle } from './SkyCanvas'

/** What the person chose on the map. A star chosen from a theme goes back to it. */
export type Chosen = { theme: number | null; star: number | null }

/** How many articles a list beside the map shows. */
const LISTED = 60

/** The galaxy: the map, and beside it (under it on a phone) what is chosen on it: the themes, one theme, one article or
 * what a search found. Everything on the map can be reached from there too. */
export function GalaxyView({
  words,
  lang,
  galaxy,
  chosen,
  onChosen,
  query,
  onQuery,
  lit,
  undo,
  onOpen,
  onKeep,
  onMarkRead,
  onMenu,
}: {
  words: Words
  lang: string
  galaxy: Galaxy
  chosen: Chosen
  onChosen: (c: Chosen) => void
  query: string
  onQuery: (q: string) => void
  /** The stars a search found, best first; null when nothing is searched. */
  lit: number[] | null
  /** What was just marked read, and how to have it back. */
  undo?: { count: number; back: () => void }
  onOpen: (s: GalaxyStar) => void
  onKeep: (s: GalaxyStar) => void
  onMarkRead: (stars: GalaxyStar[]) => void
  onMenu: () => void
}) {
  const w = words.galaxy
  const [shown, setShown] = useState<Shown>('all')
  const sky = useRef<SkyHandle>(null)
  const litSet = useMemo(() => lit && new Set(lit), [lit])
  const byId = useMemo(() => new Map(galaxy.stars.map((s) => [s.id, s])), [galaxy])
  const hues = useMemo(() => huesOf(galaxy, middles(galaxy)), [galaxy])
  const grown = useMemo(() => growing(galaxy.themes), [galaxy])

  const of = (t: number) => galaxy.stars.filter((s) => s.theme === t || s.part === t)
  function chooseTheme(id: number) {
    onChosen({ theme: id, star: null })
    sky.current?.flyTo(of(id))
  }
  function chooseStar(id: number | null) {
    const s = id === null ? undefined : byId.get(id)
    onChosen({ theme: chosen.theme, star: s?.id ?? null })
  }
  /** From a list: the map goes to it, and to those around it. */
  function goTo(s: GalaxyStar) {
    chooseStar(s.id)
    sky.current?.flyTo([s, ...s.near.map((id) => byId.get(id)).filter((n) => n !== undefined)])
  }
  function back() {
    if (chosen.star !== null) return chooseStar(null)
    const parent = theme && theme.parent >= 0 ? theme.parent : null
    onChosen({ theme: parent, star: null })
    if (parent === null) sky.current?.whole()
    else sky.current?.flyTo(of(parent))
  }

  // The map goes to what a search found.
  useEffect(() => {
    if (!lit) return
    const stars = lit.map((id) => byId.get(id)).filter((s) => s !== undefined)
    if (stars.length > 0) sky.current?.flyTo(stars)
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [lit])

  const star = chosen.star === null ? undefined : byId.get(chosen.star)
  const theme = galaxy.themes.find((t) => t.id === chosen.theme)
  const hueOfTheme = (t: GalaxyTheme): StarHue => hues.get(t.parent >= 0 ? t.parent : t.id) ?? 'slate'
  const found = lit?.map((id) => byId.get(id)).filter((s): s is GalaxyStar => !!s && isShown(s, shown))

  const list = (stars: GalaxyStar[]) => (
    <ul className="row-list flex flex-col max-lg:mx-2">
      {stars.slice(0, LISTED).map((s) => (
        <li key={s.id}>
          <button
            type="button"
            onClick={() => goTo(s)}
            className="flex min-h-11 w-full cursor-pointer items-start gap-2.5 rounded-control px-2 py-2 text-start max-lg:px-3 hover:bg-hover"
          >
            <Mark star={s} hue={hues.get(s.theme) ?? 'slate'} />
            <span className="min-w-0 flex-1">
              <span className={`line-clamp-2 text-body ${s.read ? 'text-muted' : 'text-strong'}`}>{s.title}</span>
              <span className="block truncate text-meta text-muted">{where(s, lang)}</span>
            </span>
          </button>
        </li>
      ))}
    </ul>
  )

  let panel: ReactNode
  if (star) {
    const near = star.near.map((id) => byId.get(id)).filter((s) => s !== undefined)
    panel = (
      <>
        <Head words={words} onBack={back} title={star.title}>
          <p className="text-meta text-muted">{where(star, lang)}</p>
        </Head>
        <div className="flex flex-wrap gap-2 px-5 pb-4 lg:px-4">
          <Button variant="primary" className="max-lg:min-h-11" onClick={() => onOpen(star)}>
            {w.open}
          </Button>
          <Button className="max-lg:min-h-11" disabled={!!star.kept} onClick={() => onKeep(star)}>
            <Icon name={star.kept ? 'check' : 'bookmark'} />
            {star.kept ? words.kept : words.keep}
          </Button>
        </div>
        {near.length > 0 && <Section title={w.near}>{list(near)}</Section>}
      </>
    )
  } else if (found) {
    panel = <Section title={w.found(found.length)}>{list(found)}</Section>
  } else if (theme) {
    const stars = of(theme.id).sort((a, b) => b.published.localeCompare(a.published))
    const unread = stars.filter((s) => !s.read && !s.kept && !s.later)
    const parts = galaxy.themes.filter((t) => t.parent === theme.id && t.articles > 0 && t.names.length > 0)
    panel = (
      <>
        <Head words={words} onBack={back} title={nameOf(theme) || w.unnamed}>
          <p className="text-meta text-muted">
            {[w.articles(theme.articles), theme.unread && w.unread(theme.unread), theme.kept && w.kept(theme.kept)]
              .filter(Boolean)
              .join(' · ')}
          </p>
        </Head>
        <div className="flex flex-col gap-4 px-5 pb-4 lg:px-4">
          <Weeks label={w.weeks} weeks={theme.weeks} hue={hueOfTheme(theme)} lang={lang} articles={w.articles} />
          {unread.length > 0 && (
            <Button className="self-start max-lg:min-h-11" onClick={() => onMarkRead(unread)}>
              <Icon name="check" />
              {w.markRead(unread.length)}
            </Button>
          )}
          {parts.length > 0 && (
            <div className="flex flex-wrap gap-1.5">
              {parts.map((p) => (
                <button
                  key={p.id}
                  type="button"
                  onClick={() => chooseTheme(p.id)}
                  className="min-h-7 cursor-pointer rounded-chip bg-sunken px-2 py-0.5 text-meta text-default hover:bg-hover hover:text-strong max-lg:min-h-11 max-lg:bg-surface max-lg:px-3"
                >
                  {nameOf(p)}
                </button>
              ))}
            </div>
          )}
        </div>
        <div className="border-soft py-2 lg:border-t lg:px-2">{list(stars.filter((s) => isShown(s, shown)))}</div>
      </>
    )
  } else {
    const large = galaxy.themes.filter((t) => t.parent < 0 && t.articles > 0)
    const first = [...large].sort((a, b) => b.articles - a.articles)
    panel = (
      <Section title={w.themes}>
        <ul className="row-list max-lg:mx-2">
          {first.map((t) => (
            <li key={t.id}>
              <button
                type="button"
                onClick={() => chooseTheme(t.id)}
                className="flex min-h-9 w-full cursor-pointer items-center gap-2.5 rounded-control px-2 py-1.5 text-start text-body max-lg:px-3 hover:bg-hover max-lg:min-h-11"
              >
                <span
                  aria-hidden="true"
                  data-hue={hueOfTheme(t)}
                  className="size-2 shrink-0 rounded-full bg-hue-solid"
                />
                <span className="min-w-0 flex-1 truncate text-strong">{nameOf(t) || w.unnamed}</span>
                {grown.has(t.id) && (
                  <span data-tip={w.growing} className="flex text-accent">
                    <Icon name="trending-up" label={w.growing} />
                  </span>
                )}
                <span className="text-meta text-muted tabular-nums">{t.articles.toLocaleString(lang)}</span>
              </button>
            </li>
          ))}
        </ul>
      </Section>
    )
  }

  // Without a theme there is nothing to list: the map has the whole page.
  const bare = !star && !found && !theme && !undo && !galaxy.themes.some((t) => t.parent < 0 && t.articles > 0)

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
        <SegmentedControl
          label={w.show}
          className="max-lg:order-2 max-sm:w-full max-sm:*:min-h-11"
          value={shown}
          onChange={setShown}
          options={(['all', 'unread', 'kept'] as const).map((id) => ({ id, label: w.shown[id] }))}
        />
      </header>
      <div className="flex min-h-0 flex-1 border-soft max-lg:contents lg:border-t">
        <div className="relative min-h-0 min-w-0 flex-1 border-soft max-lg:border-t">
          <SkyCanvas
            ref={sky}
            galaxy={galaxy}
            shown={shown}
            lit={litSet}
            theme={chosen.theme}
            star={star?.id ?? null}
            label={w.sky}
            onStar={chooseStar}
            onTheme={chooseTheme}
          />
          <div className="absolute right-3 bottom-3 flex flex-col overflow-hidden rounded-control border border-default bg-surface shadow-2">
            <Tool className="max-lg:hidden" name="plus" label={w.zoomIn} onClick={() => sky.current?.zoom(1.8)} />
            <Tool className="max-lg:hidden" name="minus" label={w.zoomOut} onClick={() => sky.current?.zoom(1 / 1.8)} />
            <Tool name="maximize" label={w.whole} onClick={() => sky.current?.whole()} />
          </div>
        </div>
        <aside
          aria-label={w.themes}
          className={`relative ${bare ? 'hidden!' : ''} flex min-h-0 shrink-0 flex-col border-default bg-surface max-lg:border-t lg:w-80 lg:border-l ${chosen.theme === null && !star ? 'max-lg:h-[48%]' : 'max-lg:h-[58%]'}`}
        >
          <div key={`${star?.id}/${theme?.id}/${!!found}`} className="min-h-0 flex-1 overflow-y-auto max-lg:pb-28">
            {panel}
          </div>
          {undo && (
            <div className="border-t border-default p-2 max-lg:fixed max-lg:inset-x-3 max-lg:bottom-[calc(6rem+env(safe-area-inset-bottom))] max-lg:z-bar max-lg:border-0 max-lg:p-0">
              <Notice
                tone="success"
                action={
                  <Button variant="link" size="sm" onClick={undo.back}>
                    {words.undo}
                  </Button>
                }
              >
                {w.marked(undo.count)}
              </Notice>
            </div>
          )}
        </aside>
      </div>
    </main>
  )
}

function where(s: GalaxyStar, lang: string) {
  const day = new Date(s.published).toLocaleDateString(lang, { day: 'numeric', month: 'short', year: 'numeric' })
  return s.source ? `${s.source} · ${day}` : day
}

function Head({
  words,
  title,
  onBack,
  children,
}: {
  words: Words
  title: string
  onBack: () => void
  children: ReactNode
}) {
  return (
    <div className="flex items-start gap-1 py-3 pr-4 pl-2">
      <Button
        variant="ghost"
        size="sm"
        className="ui-btn--icon shrink-0 max-lg:-my-2 max-lg:size-11"
        aria-label={words.galaxy.back}
        onClick={onBack}
      >
        <Icon name="arrow-left" />
      </Button>
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <h2 className="text-title break-words text-strong">{title}</h2>
        {children}
      </div>
    </div>
  )
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="pb-3 lg:px-2">
      <h2 className="px-5 lg:px-2 pt-4 pb-1.5 text-h3 text-strong">{title}</h2>
      {children}
    </section>
  )
}

function Tool({
  name,
  label,
  onClick,
  className = '',
}: {
  name: IconName
  label: string
  onClick: () => void
  className?: string
}) {
  return (
    <button
      type="button"
      aria-label={label}
      onClick={onClick}
      className={`flex size-9 cursor-pointer items-center justify-center text-muted hover:bg-hover hover:text-strong max-lg:size-11 ${className}`}
    >
      <Icon name={name} />
    </button>
  )
}

/** A star as the map draws it. */
function Dot({ kind, hue }: { kind: 'kept' | 'unread' | 'read'; hue: StarHue }) {
  return (
    <span aria-hidden="true" data-hue={hue} className="flex size-3 shrink-0 items-center justify-center">
      {kind === 'kept' ? (
        <span className="flex size-3 items-center justify-center rounded-full border-[1.5px] border-hue-solid">
          <span className="size-1.5 rounded-full bg-hue-solid" />
        </span>
      ) : (
        <span className={`rounded-full bg-hue-solid ${kind === 'unread' ? 'size-2' : 'size-1.5 opacity-60'}`} />
      )}
    </span>
  )
}

const Mark = ({ star, hue }: { star: GalaxyStar; hue: StarHue }) => (
  <span className="mt-1">
    <Dot kind={star.kept ? 'kept' : star.read ? 'read' : 'unread'} hue={hue} />
  </span>
)

/** The articles of the last weeks, one column each. */
function Weeks({
  weeks,
  hue,
  label,
  lang,
  articles,
}: {
  weeks: number[]
  hue: StarHue
  label: string
  lang: string
  articles: (n: number) => string
}) {
  const top = Math.max(1, ...weeks)
  return (
    <ol aria-label={label} data-tip={label} data-hue={hue} className="flex h-12 items-end gap-0.5">
      {weeks.map((n, i) => (
        <li key={i} data-tip={articles(n)} className="flex h-full flex-1 items-end">
          <span className="sr-only">{n.toLocaleString(lang)}</span>
          <span
            aria-hidden="true"
            className="w-full rounded-t-chip bg-hue-solid"
            style={{ height: `max(2px, ${(100 * n) / top}%)` }}
          />
        </li>
      ))}
    </ol>
  )
}
