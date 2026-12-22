import type { Meta, StoryObj } from '@storybook/react-vite'
import type { ReactNode } from 'react'
import { it as words } from '../i18n/words'
import { Sidebar as AppSidebar } from '../reader/Sidebar'
import { TabBar } from '../reader/TabBar'
import { Button, hueOf, Icon, type IconName } from '../ui'
import { labels, sources, watchers } from './api-fixtures'

// Proposals for the page of today's five, asked by the maintainer on 2026-12-22: the reasons are too long, the article
// card differs from the list's, the "Chosen by your signals" strip should be smaller, and the page lacks structure and
// depth. "La scheda" is the one card for every list, the same in A, B and C. The three pages differ in how they are
// organised: A one line and the five, B the five under the reason that chose them, C the five with the day beside them,
// in the pane that is empty until an article opens. Shots: `make proposal-shots NAME=five-page`.
const meta: Meta = { title: 'Proposals/five-page', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}

type Kind = 'covered' | 'echo' | 'taste' | 'rule' | 'recent'
type Pick = {
  source: string
  title: string
  minutes: number
  kind: Kind
  /** The reason in a word or two, on the card. */
  badge: string
  /** The whole reason, on hover or in the sheet. */
  why: string
  read?: boolean
}

const icons: Record<Kind, IconName> = {
  covered: 'newspaper',
  echo: 'library',
  taste: 'heart',
  rule: 'layers',
  recent: 'clock',
}

const picks: Pick[] = [
  {
    source: 'Il Post',
    title: 'Il governo ha approvato il decreto sulle bollette',
    minutes: 4,
    kind: 'covered',
    badge: '5 fonti',
    why: 'Ne parlano 5 delle tue fonti',
    read: true,
  },
  {
    source: 'Engineering Leadership',
    title: 'Come si riconosce un buon tech lead prima di promuoverlo',
    minutes: 7,
    kind: 'taste',
    badge: 'Tra le più lette',
    why: 'Di Engineering Leadership apri 10 articoli su 10',
  },
  {
    source: 'SQLite News',
    title: 'SQLite 3.52 porta le colonne generate negli indici',
    minutes: 6,
    kind: 'echo',
    badge: 'Dalla memoria',
    why: 'Riprende «SQLite in production», che hai conservato',
  },
  {
    source: 'Valigia Blu',
    title: 'Cosa cambia con la nuova legge europea sull’intelligenza artificiale, spiegato a chi scrive software',
    minutes: 9,
    kind: 'covered',
    badge: '3 fonti',
    why: 'Ne parlano 3 delle tue fonti',
  },
  {
    source: 'Quanta Magazine',
    title: 'Una nuova dimostrazione del teorema dei quattro colori',
    minutes: 11,
    kind: 'taste',
    badge: 'Tra le più lette',
    why: 'Di Quanta Magazine apri 9 articoli su 10',
  },
]

const bench: Pick[] = [
  {
    source: 'The Go Blog',
    title: 'Go 1.26: cosa cambia per i server',
    minutes: 7,
    kind: 'rule',
    badge: 'Regola: Go',
    why: 'La tua regola «Go»',
  },
  {
    source: 'Internazionale',
    title: 'Come funziona il nuovo sistema di allerta meteo',
    minutes: 5,
    kind: 'recent',
    badge: 'Appena uscito',
    why: 'Uscito 1 ora fa',
  },
  {
    source: 'NASA',
    title: 'La mappa più profonda del fondale oceanico finora',
    minutes: 3,
    kind: 'recent',
    badge: 'Recente',
    why: 'Uscito 6 ore fa',
  },
]

const left = picks.filter((p) => !p.read)
const minutesLeft = left.reduce((n, p) => n + p.minutes, 0)

/** The reason as a badge; the whole of it shows on hover, on focus, and in the sheet on a phone. Small, its icon only,
 * while the actions show beside it. */
function Badge({ p, small }: { p: Pick; small?: boolean }) {
  return (
    <span
      title={p.why}
      className="inline-flex shrink-0 items-center gap-1 rounded-full bg-accent-soft px-2 py-0.5 text-hint text-accent"
    >
      <Icon name={icons[p.kind]} size="xs" />
      <span className={small ? 'lg:sr-only' : ''}>{p.badge}</span>
    </span>
  )
}

function Act({ icon, label }: { icon: IconName; label: string }) {
  return (
    <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={label} title={label}>
      <Icon name={icon} size="sm" />
    </Button>
  )
}

/** The one article card: who, how long and why on a line, the title under it, and nothing else. With a pointer the
 * actions show at the end of the line, over no text; on a phone the dots open them in a sheet, and swipes stay. */
function Card({ p, badge = true, hover }: { p: Pick; badge?: boolean; hover?: boolean }) {
  return (
    <div className={`relative flex rounded-card ${hover ? 'bg-hover' : ''}`}>
      <button type="button" className="flex min-w-0 flex-1 cursor-pointer flex-col gap-1 px-3 py-3 text-left">
        <span
          className={`flex w-full min-w-0 items-center gap-2 text-meta text-muted max-lg:pe-9 ${hover ? 'lg:pe-42' : ''}`}
        >
          {p.read ? (
            <Icon name="check" size="xs" label="Letto" className="shrink-0 text-accent" />
          ) : (
            <span
              aria-hidden="true"
              data-hue={hueOf(p.source)}
              className="mx-0.5 size-2 shrink-0 rounded-full bg-hue-solid"
            />
          )}
          <span className="truncate">{p.source}</span>
          <span aria-hidden="true">·</span>
          <span className="shrink-0 tabular-nums">{p.minutes} min</span>
          {badge && !p.read && <Badge p={p} small={hover} />}
        </span>
        <span className={`line-clamp-2 text-body font-semibold ${p.read ? 'text-muted' : 'text-strong'}`}>
          {p.title}
        </span>
      </button>
      {hover && (
        <span className="absolute end-1 top-1 flex items-center max-lg:hidden">
          <Act icon="clock" label="Più tardi" />
          <Act icon="layers" label="In una raccolta" />
          <Act icon="x" label="Salta" />
          <Act icon="thumbs-up" label="Più come questo" />
          <Act icon="thumbs-down" label="Meno come questo" />
        </span>
      )}
      <span className="absolute end-0 top-0 lg:hidden">
        <Button variant="ghost" className="ui-btn--icon" aria-label={`Perché e azioni: ${p.title}`}>
          <Icon name="ellipsis" size="sm" />
        </Button>
      </span>
    </div>
  )
}

function Cards({ list, badge, hover }: { list: Pick[]; badge?: boolean; hover?: number }) {
  return (
    <ul className="flex flex-col">
      {list.map((p, i) => (
        <li key={p.title}>
          <Card p={p} badge={badge} hover={hover === i} />
        </li>
      ))}
    </ul>
  )
}

/** How far the five are, as five small segments. */
function Progress() {
  return (
    <span role="img" aria-label="1 di 5 letti" className="flex gap-1">
      {picks.map((p) => (
        <span key={p.title} className={`h-1 w-4 rounded-full ${p.read ? 'bg-accent' : 'bg-selected'}`} />
      ))}
    </span>
  )
}

/** The page's head, the same in the three: the name, and one quiet line with the progress and the time left. How they
 * were chosen is behind one button. */
function Head({ how = true }: { how?: boolean }) {
  return (
    <header className="flex items-center gap-3 px-3 pt-4 pb-3">
      <div className="flex min-w-0 flex-1 flex-col gap-1.5">
        <h1 className="text-h2 text-strong">I tuoi 5 di oggi</h1>
        <p className="flex items-center gap-2 text-meta text-muted">
          <Progress />
          <span>ancora {minutesLeft} min</span>
        </p>
      </div>
      {how && (
        <Button variant="secondary" size="sm" aria-haspopup="dialog">
          <Icon name="sparkles" size="sm" />
          Come ho scelto
        </Button>
      )}
    </header>
  )
}

/** The app around the page: the sidebar and, on a computer, the pane where an article opens. */
function Frame({ children, pane }: { children: ReactNode; pane?: ReactNode }) {
  return (
    <div className="flex min-h-dvh bg-canvas lg:h-dvh">
      <div className="w-60 shrink-0 border-r border-default max-lg:hidden">
        <AppSidebar
          words={words}
          me={{ email: 'ada@example.com', name: 'Ada' }}
          version="0.4.0"
          place={{ show: 'unread' }}
          sources={sources}
          labels={labels}
          talked={[]}
          watchers={watchers}
          onPlace={nothing}
          onNewWatcher={nothing}
          onMemory={nothing}
          onStatsPage={nothing}
          onSourcesPage={nothing}
          onRoutesPage={nothing}
          onSearch={nothing}
          onAdd={nothing}
          onSettings={nothing}
        />
      </div>
      <div className="flex min-w-0 flex-1 max-lg:flex-col max-lg:pb-28">
        <main className="min-w-0 px-2 lg:flex-1 lg:overflow-y-auto lg:border-r lg:border-default">{children}</main>
        <div className={`bg-surface lg:w-[56%] lg:overflow-y-auto ${pane ? '' : 'max-lg:hidden'}`}>
          {pane ?? (
            <p className="flex h-full items-center justify-center p-10 text-meta text-muted">
              Scegli un articolo, o premi j e k
            </p>
          )}
        </div>
      </div>
      <TabBar words={words} current="today" dot onTab={nothing} onAsk={nothing} />
    </div>
  )
}

/* A: Una riga. The page is the five and nothing else. The strip becomes one button, "Come ho scelto", that opens the
   signals and "Scegli di nuovo". The next one waits under the five. */
function OneLine() {
  return (
    <Frame>
      <Head />
      <Cards list={picks} hover={1} />
      <div className="mt-3 border-t border-soft pt-2">
        <h2 className="px-3 py-1.5 text-meta font-medium text-muted">Se ne scarti uno</h2>
        <Cards list={bench.slice(0, 1)} />
      </div>
    </Frame>
  )
}

/* B: Per motivo. The reasons are the structure: each group says once why its articles are here, so the cards need no
   badge. */
function ByReason() {
  const groups: { kind: Kind; name: string }[] = [
    { kind: 'covered', name: 'Ne parlano in tanti' },
    { kind: 'echo', name: 'Riprende la tua memoria' },
    { kind: 'taste', name: 'Dalle fonti che leggi di più' },
  ]
  return (
    <Frame>
      <Head />
      <div className="flex flex-col gap-4">
        {groups.map((g) => (
          <section key={g.kind} aria-label={g.name}>
            <h2 className="flex items-center gap-2 px-3 py-1.5 text-meta font-medium text-accent">
              <Icon name={icons[g.kind]} size="xs" />
              {g.name}
            </h2>
            <Cards list={picks.filter((p) => p.kind === g.kind)} badge={false} />
          </section>
        ))}
      </div>
    </Frame>
  )
}

const weights: { kind: Kind; name: string; share: number }[] = [
  { kind: 'covered', name: 'Ne parlano più fonti', share: 42 },
  { kind: 'taste', name: 'Le fonti che leggi di più', share: 33 },
  { kind: 'echo', name: 'La tua memoria', share: 15 },
  { kind: 'recent', name: 'Appena usciti', share: 10 },
]

const outside = [
  { name: 'Notizie', n: 118 },
  { name: 'Tech', n: 64 },
  { name: 'Scienza', n: 27 },
]

/** The day around the five: from how many they come, what counted, who is next, and where the others are. */
function Day() {
  const h = 'text-body font-semibold text-strong'
  return (
    <div className="mx-auto flex max-w-[36rem] flex-col gap-8 px-5 py-6 lg:px-8 lg:py-8">
      <section aria-labelledby="chosen" className="flex flex-col gap-4">
        <div className="flex items-center gap-2">
          <h2 id="chosen" className={`${h} flex-1`}>
            Come ho scelto
          </h2>
          <Act icon="rotate-ccw" label="Scegli di nuovo" />
          <Act icon="settings" label="Cambia cosa conta" />
        </div>
        <p className="flex items-center gap-3 text-strong tabular-nums">
          <span className="text-h1">214</span>
          <span className="text-meta text-muted">articoli da 61 fonti</span>
          <Icon name="arrow-right" size="sm" className="text-muted" />
          <span className="text-h1 text-accent">5</span>
          <span className="text-meta text-muted">per te</span>
        </p>
        <ul className="flex flex-col gap-2.5">
          {weights.map((w) => (
            <li key={w.kind} className="flex items-center gap-3 text-meta text-default">
              <Icon name={icons[w.kind]} size="sm" className="shrink-0 text-muted" />
              <span className="min-w-0 flex-1 truncate">{w.name}</span>
              <span className="h-1.5 w-28 shrink-0 overflow-hidden rounded-full bg-sunken lg:w-44">
                <span className="block h-full rounded-full bg-accent" style={{ width: `${(w.share / 42) * 100}%` }} />
              </span>
            </li>
          ))}
        </ul>
      </section>
      <section aria-labelledby="bench" className="flex flex-col gap-1">
        <h2 id="bench" className={h}>
          I prossimi
        </h2>
        <div className="-mx-3">
          <Cards list={bench} />
        </div>
      </section>
      <section aria-labelledby="outside" className="flex flex-col gap-1">
        <h2 id="outside" className={h}>
          Rimasti fuori
        </h2>
        <ul className="-mx-3">
          {outside.map((o) => (
            <li key={o.name}>
              <button
                type="button"
                className="flex min-h-11 w-full cursor-pointer items-center gap-3 rounded-control px-3 text-left text-body text-default hover:bg-hover"
              >
                <Icon name="folder" size="sm" className="text-muted" />
                <span className="flex-1">{o.name}</span>
                <span className="text-meta text-muted tabular-nums">{o.n}</span>
                <Icon name="chevron-right" size="sm" className="text-muted" />
              </button>
            </li>
          ))}
        </ul>
      </section>
    </div>
  )
}

/* C: La giornata accanto (recommended). The five stay as bare as in A. The pane beside them, empty today until an
   article opens, tells the day: 214 articles down to 5, what counted, the next three, and where the others are, each
   a way in. On a phone the same follows the five. */
function DayBeside() {
  return (
    <Frame pane={<Day />}>
      <Head how={false} />
      <Cards list={picks} hover={1} />
    </Frame>
  )
}

function State({ name, children }: { name: string; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-1">
      <h2 className="px-3 text-hint text-muted">{name}</h2>
      {children}
    </section>
  )
}

/** What a badge says when asked: the whole reason, every signal with its weight. */
function WhyBox({ p }: { p: Pick }) {
  const parts: [IconName, string, number][] = [
    [icons[p.kind], p.why, 100],
    ['clock', 'Uscito 3 ore fa', 30],
  ]
  return (
    <ul className="flex flex-col gap-2">
      {parts.map(([icon, text, w]) => (
        <li key={text} className="flex items-center gap-2 text-meta text-default">
          <Icon name={icon} size="xs" className="shrink-0 text-muted" />
          <span className="min-w-0 flex-1">{text}</span>
          <span className="h-1.5 w-14 shrink-0 overflow-hidden rounded-full bg-sunken">
            <span className="block h-full rounded-full bg-accent" style={{ width: `${w}%` }} />
          </span>
        </li>
      ))}
    </ul>
  )
}

/* La scheda: the one card in each of its states, for the five, every list, a search, a watcher and similar articles. */
function TheCard() {
  return (
    <main className="min-h-dvh bg-canvas px-2 py-6 lg:px-10">
      <h1 className="sr-only">La scheda</h1>
      <div className="flex max-w-[30rem] flex-col gap-6">
        <State name="A riposo">
          <Card p={picks[1]} />
        </State>
        <div className="max-lg:hidden">
          <State name="Col puntatore sopra">
            <Card p={picks[3]} hover />
          </State>
        </div>
        <div className="max-lg:hidden">
          <State name="Col puntatore sul motivo">
            <Card p={picks[1]} />
            <div className="ms-44 w-72 rounded-card border border-default bg-pop p-3 shadow-2">
              <WhyBox p={picks[1]} />
            </div>
          </State>
        </div>
        <State name="Già letto">
          <Card p={picks[0]} />
        </State>
        <State name="In una lista qualsiasi, senza motivo">
          <Card p={bench[2]} badge={false} />
        </State>
      </div>
    </main>
  )
}

/* Sul telefono: there is no pointer to rest, so the dots open a sheet with the whole reason and every action, named. */
function Sheet() {
  const actions: [IconName, string][] = [
    ['clock', 'Più tardi'],
    ['layers', 'Metti in una raccolta'],
    ['x', 'Salta'],
    ['thumbs-up', 'Più come questo'],
    ['thumbs-down', 'Meno come questo'],
  ]
  return (
    <div className="relative mx-auto min-h-dvh max-w-[24.375rem] overflow-hidden bg-canvas">
      <div className="px-2" aria-hidden="true" inert>
        <Head />
        <Cards list={picks} />
      </div>
      <div className="absolute inset-0 bg-strong/30" />
      <div
        role="dialog"
        aria-label={picks[1].title}
        className="absolute inset-x-0 bottom-0 flex flex-col gap-4 rounded-t-card bg-pop px-4 pt-5 pb-8 shadow-3"
      >
        <p className="text-body font-semibold text-strong">{picks[1].title}</p>
        <WhyBox p={picks[1]} />
        <ul className="-mx-2 border-t border-soft pt-2">
          {actions.map(([icon, name]) => (
            <li key={name}>
              <button
                type="button"
                className="flex min-h-11 w-full cursor-pointer items-center gap-3 rounded-control px-2 text-left text-body text-default hover:bg-hover"
              >
                <Icon name={icon} size="sm" className="text-muted" />
                {name}
              </button>
            </li>
          ))}
        </ul>
      </div>
    </div>
  )
}

export const A_Una_riga: StoryObj = { name: 'A · Una riga', render: () => <OneLine /> }
export const B_Per_motivo: StoryObj = { name: 'B · Per motivo', render: () => <ByReason /> }
export const C_La_giornata_accanto: StoryObj = { name: 'C · La giornata accanto', render: () => <DayBeside /> }
export const La_scheda: StoryObj = { name: 'La scheda', render: () => <TheCard /> }
export const Sul_telefono: StoryObj = { name: 'Sul telefono', render: () => <Sheet /> }
