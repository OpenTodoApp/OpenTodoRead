import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState, type ReactNode } from 'react'
import { it } from '../i18n/words'
import { Sidebar } from '../reader/Sidebar'
import { TabBar, tabBarRoom } from '../reader/TabBar'
import { clock } from '../reader/episodes'
import { Button, Icon, Sheet } from '../ui'
import binario from './covers/binario.svg'
import mare from './covers/mare.svg'
import notte from './covers/notte.svg'
import piano from './covers/piano.svg'
import pioggia from './covers/pioggia.svg'
import primi from './covers/primi.svg'
import radici from './covers/radici.svg'
import stanza from './covers/stanza.svg'

// "Podcasts must have an area of their own. I do not want them to end up in the heap of the articles. And it must be
// beautiful" (the maintainer, 2026-12-27). Listen becomes Podcast, the one place of episodes: they leave Today, the
// lists, Explore and the library. What makes the place is the podcasts' own covers, which Read does not show today: the
// colour of the page comes from the one being heard. Three first pages to choose from: A "In copertina", the episode to
// go on with, then the shelf and what is new by day; B "Quanto tempo hai?", what fits in the time one has; C "La parete",
// only the covers. The page of one podcast and that of what is being heard are the same in all three.
// Shots: `FULL=1 make proposal-shots NAME=podcasts`.
const meta: Meta = { title: 'Proposals/podcasts', parameters: { layout: 'fullscreen' } }
export default meta

type Show = { id: string; name: string; cover: string; about: string }
type Episode = { id: number; show: Show; title: string; minutes: number; day: string; at?: number; heard?: boolean }

const show = (id: string, name: string, cover: string, about = ''): Show => ({ id, name, cover, about })
const sea = show(
  'mare',
  'Voci di mare',
  mare,
  'Chi vive sulla costa racconta: fari, porti, tempeste, e le persone che restano quando la stagione finisce.',
)
const late = show('notte', 'Fuori orario', notte)
const room = show('stanza', 'La stanza accanto', stanza)
const roots = show('radici', 'Radici', radici)
const floor = show('piano', 'Quarto piano', piano)
const rain = show('pioggia', 'Dopo la pioggia', pioggia)
const primes = show('primi', 'Numeri primi', primi)
const track = show('binario', 'Binario 9', binario)
const shows = [sea, late, floor, room, primes, track, roots, rain]

const episodes: Episode[] = [
  { id: 1, show: sea, title: 'Il guardiano del faro che scriveva il tempo', minutes: 47, day: 'Oggi', at: 0.62 },
  { id: 2, show: late, title: 'Chi tiene accesa la città alle quattro', minutes: 28, day: 'Oggi' },
  { id: 3, show: floor, title: 'La signora del terzo che conosce tutti', minutes: 19, day: 'Oggi' },
  { id: 4, show: primes, title: 'Perché le cicale contano fino a diciassette', minutes: 12, day: 'Ieri' },
  { id: 5, show: room, title: 'Quello che non ci siamo detti a tavola', minutes: 54, day: 'Ieri' },
  { id: 6, show: track, title: 'L’ultimo treno per la montagna', minutes: 33, day: 'Ieri' },
  { id: 7, show: roots, title: 'Un orto dove prima c’era un parcheggio', minutes: 26, day: 'Questa settimana' },
  { id: 8, show: rain, title: 'L’odore della terra ha un nome', minutes: 9, day: 'Questa settimana' },
]

const serif = 'font-serif text-strong'
const heading = `${serif} text-[1.375rem] leading-tight`

const words = it
const none = () => {}

/** The app around a page, with the place of the podcasts as the current one. */
function Frame({ children, whole = false }: { children: ReactNode; whole?: boolean }) {
  return (
    <div className={`flex min-h-dvh flex-col bg-surface lg:h-dvh lg:min-h-0 lg:bg-sidebar ${whole ? '' : tabBarRoom}`}>
      <div className="flex w-full flex-1 lg:min-h-0">
        {!whole && (
          <aside className="hidden w-60 shrink-0 lg:block">
            <Sidebar
              words={words}
              me={{ id: 'u', email: 'ada@example.org', name: 'Ada' } as never}
              home="podcasts"
              pins={[
                { kind: 'folder', ref: 'Città', name: 'Città' },
                { kind: 'label', ref: 'Da citare', name: 'Da citare' },
              ]}
              sources={[]}
              watchers={[]}
              onArrange={() => {}}
              onPlace={none}
              onHome={none}
              onSearch={none}
              onTime={none}
              onSettings={none}
            />
          </aside>
        )}
        <Sheet whole={whole}>{children}</Sheet>
      </div>
      {!whole && <TabBar words={words} current="podcasts" onTab={none} onAsk={none} />}
    </div>
  )
}

function Cover({ of, className = '' }: { of: Show; className?: string }) {
  return (
    <img
      src={of.cover}
      alt=""
      className={`aspect-square bg-sunken object-cover shadow-2 ring-1 ring-black/5 dark:ring-white/10 ${className}`}
    />
  )
}

/** The colour of a cover, spread behind the head of a page and gone before the rest of it. */
function Glow({ of, strong = false }: { of: Show; strong?: boolean }) {
  return (
    <div
      aria-hidden="true"
      className={`pointer-events-none absolute inset-x-0 top-0 overflow-hidden ${strong ? 'h-full' : 'h-[36rem] mask-b-from-20%'}`}
    >
      <img
        src={of.cover}
        alt=""
        className={`size-full scale-125 object-cover blur-[72px] saturate-150 ${strong ? 'opacity-45 dark:opacity-40' : 'opacity-35 dark:opacity-40'}`}
      />
    </div>
  )
}

function PlayRound({ title, big = false, on = false }: { title: string; big?: boolean; on?: boolean }) {
  return (
    <button
      type="button"
      aria-label={`${on ? 'Pausa' : 'Ascolta'}: ${title}`}
      className={`grid shrink-0 cursor-pointer place-items-center rounded-full ${big ? 'size-16 bg-accent text-on-accent shadow-2 hover:bg-accent-hover' : 'size-11 border border-default bg-surface text-strong hover:bg-hover'}`}
    >
      <Icon name={on ? 'pause' : 'play'} size={big ? 'lg' : 'md'} className="fill-current" />
    </button>
  )
}

const Track = ({ at, className = '' }: { at: number; className?: string }) => (
  <span aria-hidden="true" className={`block h-1 overflow-hidden rounded-full bg-stat-track ${className}`}>
    <span className="block h-full rounded-full bg-accent" style={{ width: `${at * 100}%` }} />
  </span>
)

const left = (e: Episode) => (e.at ? `ancora ${Math.ceil(e.minutes * (1 - e.at))} min` : `${e.minutes} min`)

function Row({ e, plain = false }: { e: Episode; plain?: boolean }) {
  return (
    <li className="flex items-center gap-4">
      {!plain && <Cover of={e.show} className="size-16 rounded-card" />}
      <div className="min-w-0 flex-1">
        <p className="truncate text-meta text-muted">
          {plain ? e.day : e.show.name} · {left(e)}
        </p>
        <h3 className={`mt-0.5 font-serif text-[1.1875rem] leading-snug ${e.heard ? 'text-muted' : 'text-strong'}`}>
          <button type="button" className="line-clamp-2 cursor-pointer text-left">
            {e.title}
          </button>
        </h3>
        {e.at && <Track at={e.at} className="mt-2 max-w-48" />}
      </div>
      {e.heard ? <Icon name="check" label="Ascoltato" className="mx-3.5 text-accent" /> : <PlayRound title={e.title} />}
    </li>
  )
}

function Head({ children }: { children?: ReactNode }) {
  return (
    <header className="flex items-center gap-1">
      <Button variant="ghost" className="ui-btn--icon -ms-3 size-11 lg:hidden" aria-label="Menu">
        <Icon name="menu" />
      </Button>
      <h1 className={`${serif} flex-1 text-[2rem] leading-[1.12] tracking-[-0.015em]`}>Podcast</h1>
      {children}
      <Button variant="ghost" className="ui-btn--icon size-11" aria-label="Cerca nei podcast">
        <Icon name="search" />
      </Button>
      <Button variant="ghost" className="ui-btn--icon size-11" aria-label="Segui un podcast">
        <Icon name="plus" />
      </Button>
    </header>
  )
}

const Page = ({ glow, children }: { glow?: Show; children: ReactNode }) => (
  <main aria-label="Podcast" className="relative min-w-0 flex-1 bg-surface lg:min-h-0 lg:overflow-y-auto">
    {glow && <Glow of={glow} />}
    <div className="relative mx-auto w-full max-w-[66rem] px-5 pt-6 pb-16 lg:px-12 lg:pt-10">{children}</div>
  </main>
)

const byDay = (list: Episode[]) =>
  [...new Set(list.map((e) => e.day))].map((d) => [d, list.filter((e) => e.day === d)] as const)

export const ACopertina: StoryObj = {
  name: 'A · In copertina',
  render: () => {
    const [now, ...rest] = episodes
    return (
      <Frame>
        <Page glow={now.show}>
          <Head />
          <section
            aria-label="Riprendi"
            className="mt-6 grid items-center gap-7 lg:mt-10 lg:grid-cols-[18rem_1fr] lg:gap-12"
          >
            <Cover of={now.show} className="mx-auto w-full max-w-72 rounded-surface shadow-3 lg:max-w-none" />
            <div className="min-w-0">
              <p className="text-meta text-default">{now.show.name}</p>
              <h2 className={`${serif} mt-2 text-[1.875rem] leading-[1.12] tracking-[-0.015em] lg:text-[2.75rem]`}>
                {now.title}
              </h2>
              <div className="mt-7 flex items-center gap-5">
                <PlayRound big title={now.title} />
                <div className="min-w-0 max-w-96 flex-1">
                  <Track at={now.at!} />
                  <p className="mt-2 text-meta text-default">{left(now)}</p>
                </div>
              </div>
            </div>
          </section>

          <section className="mt-14 lg:mt-16">
            <h2 className={heading}>I tuoi podcast</h2>
            <ul className="-mx-5 mt-5 flex snap-x scroll-px-5 gap-4 overflow-x-auto px-5 pb-3 [scrollbar-width:none] lg:mx-0 lg:grid lg:grid-cols-6 lg:gap-5 lg:overflow-visible lg:px-0">
              {shows.slice(0, 6).map((s) => (
                <li key={s.id} className="w-32 shrink-0 snap-start lg:w-auto">
                  <button type="button" className="block w-full cursor-pointer text-left">
                    <Cover of={s} className="w-full rounded-card" />
                    <span className="mt-2.5 block truncate text-body font-medium text-strong">{s.name}</span>
                  </button>
                </li>
              ))}
            </ul>
          </section>

          {byDay(rest).map(([day, list]) => (
            <section key={day} className="mt-12">
              <h2 className={heading}>{day}</h2>
              <ul className="mt-5 grid gap-x-12 gap-y-6 lg:grid-cols-2">
                {list.map((e) => (
                  <Row key={e.id} e={e} />
                ))}
              </ul>
            </section>
          ))}
        </Page>
      </Frame>
    )
  },
}

const times = [10, 20, 30, 45, 60]

function WithTime() {
  const [time, setTime] = useState(30)
  const need = (e: Episode) => Math.ceil(e.minutes * (1 - (e.at ?? 0)))
  const fit = episodes.filter((e) => need(e) <= time).sort((a, b) => need(b) - need(a))
  const longer = episodes.filter((e) => need(e) > time)
  return (
    <Frame>
      <Page glow={(fit[0] ?? longer[0]).show}>
        <Head />
        <section className="mt-8 lg:mt-12">
          <h2 className={`${serif} text-[2.25rem] leading-[1.1] tracking-[-0.02em] lg:text-[3.25rem]`}>
            Quanto tempo hai?
          </h2>
          <div role="radiogroup" aria-label="Quanto tempo hai?" className="mt-6 flex flex-wrap gap-2">
            {times.map((t) => (
              <button
                key={t}
                type="button"
                role="radio"
                aria-checked={t === time}
                onClick={() => setTime(t)}
                className={`h-12 min-w-14 cursor-pointer rounded-full px-5 font-serif text-[1.25rem] ${t === time ? 'bg-accent text-on-accent shadow-2' : 'border border-default bg-surface text-strong hover:bg-hover'}`}
              >
                {t === 60 ? 'un’ora' : t}
              </button>
            ))}
          </div>
        </section>
        <ul className="mt-10 grid gap-x-6 gap-y-9 lg:grid-cols-3">
          {fit.slice(0, 3).map((e) => (
            <li key={e.id} className="min-w-0">
              <div className="relative">
                <Cover of={e.show} className="w-full rounded-surface shadow-3" />
                <span className="absolute right-3 bottom-3">
                  <PlayRound title={e.title} />
                </span>
              </div>
              <p className="mt-4 text-meta text-muted">
                {e.show.name} · {left(e)}
              </p>
              <h3 className={`${serif} mt-1 text-[1.375rem] leading-[1.2]`}>
                <button type="button" className="cursor-pointer text-left">
                  {e.title}
                </button>
              </h3>
            </li>
          ))}
        </ul>
        {longer.length > 0 && (
          <section className="mt-14">
            <h2 className={heading}>Per quando ne hai di più</h2>
            <ul className="mt-5 grid gap-x-12 gap-y-6 lg:grid-cols-2">
              {longer.map((e) => (
                <Row key={e.id} e={e} />
              ))}
            </ul>
          </section>
        )}
      </Page>
    </Frame>
  )
}

export const BTempo: StoryObj = { name: 'B · Quanto tempo hai', render: () => <WithTime /> }

export const CParete: StoryObj = {
  name: 'C · La parete',
  render: () => (
    <Frame>
      <Page>
        <Head />
        <ul className="mt-6 grid grid-cols-2 gap-x-4 gap-y-8 lg:mt-8 lg:grid-cols-4 lg:gap-x-6 lg:gap-y-10">
          {episodes.map((e) => (
            <li key={e.id} className="min-w-0">
              <div className="relative">
                <Cover of={e.show} className="w-full rounded-surface" />
                <span className="absolute right-2.5 bottom-2.5">
                  <PlayRound title={e.title} />
                </span>
              </div>
              {e.at && <Track at={e.at} className="mt-2.5" />}
              <h2 className={`${serif} mt-3 text-[1.125rem] leading-snug`}>
                <button type="button" className="line-clamp-3 cursor-pointer text-left">
                  {e.title}
                </button>
              </h2>
              <p className="mt-1 text-meta text-muted">{left(e)}</p>
            </li>
          ))}
        </ul>
      </Page>
    </Frame>
  ),
}

const ofSea: Episode[] = [
  { ...episodes[0], day: 'Oggi' },
  { id: 21, show: sea, title: 'Chi conta le rondini', minutes: 38, day: '13 dicembre' },
  { id: 22, show: sea, title: 'Il mare di notte', minutes: 41, day: '6 dicembre' },
  { id: 23, show: sea, title: 'Una boa con un nome di donna', minutes: 35, day: '29 novembre', heard: true },
  { id: 24, show: sea, title: 'La rete che pesca bottiglie', minutes: 44, day: '22 novembre', heard: true },
]

export const UnPodcast: StoryObj = {
  name: 'Un podcast',
  render: () => (
    <Frame>
      <Page glow={sea}>
        <Button variant="ghost" className="-ms-3 max-lg:min-h-11">
          <Icon name="arrow-left" /> Podcast
        </Button>
        <section className="mt-4 grid items-end gap-6 lg:mt-6 lg:grid-cols-[15rem_1fr] lg:gap-10">
          <Cover of={sea} className="w-44 rounded-surface shadow-3 lg:w-full" />
          <div className="min-w-0">
            <h1 className={`${serif} text-[2.25rem] leading-[1.08] tracking-[-0.02em] lg:text-[3.25rem]`}>
              {sea.name}
            </h1>
            <p className="mt-3 max-w-[56ch] text-prose text-default">{sea.about}</p>
            <div className="mt-5 flex gap-2">
              <Button variant="primary" className="max-lg:min-h-11">
                <Icon name="play" /> Riprendi
              </Button>
              <Button variant="ghost" className="max-lg:min-h-11">
                <Icon name="pin" /> Fissa
              </Button>
            </div>
          </div>
        </section>
        <ul className="mt-12 flex max-w-[48rem] flex-col gap-7 lg:mt-14">
          {ofSea.map((e) => (
            <Row key={e.id} e={e} plain />
          ))}
        </ul>
      </Page>
    </Frame>
  ),
}

const said = [
  'Il primo quaderno comincia il tre marzo del 1961. Vento da nord-ovest, mare lungo, una nave svedese che non risponde.',
  'Lo ha aperto sua figlia, quarant’anni dopo, convinta di trovarci delle bollette.',
  'Invece c’era il tempo. Tre volte al giorno, per trentun anni, con la stessa penna.',
  'E ogni tanto, in mezzo al vento, una riga che col vento non c’entrava niente.',
  '«Oggi Anna ha imparato a fischiare.»',
]

export const InAscolto: StoryObj = {
  name: 'In ascolto',
  render: () => {
    const e = episodes[0]
    const length = e.minutes * 60
    const at = length * e.at!
    return (
      <Frame whole>
        <main aria-label={e.title} className="relative flex min-w-0 flex-1 flex-col overflow-hidden bg-surface">
          <Glow of={e.show} strong />
          <div className="relative flex items-center justify-between px-3 pt-3 lg:px-5 lg:pt-4">
            <Button variant="ghost" className="ui-btn--icon size-11" aria-label="Chiudi">
              <Icon name="chevron-right" className="rotate-90" />
            </Button>
            <Button variant="ghost" className="ui-btn--icon size-11" aria-label="Altro">
              <Icon name="ellipsis" />
            </Button>
          </div>
          <div className="relative mx-auto grid w-full max-w-[72rem] flex-1 content-center gap-8 px-6 pb-10 lg:grid-cols-[24rem_1fr] lg:items-center lg:gap-20 lg:px-12">
            <div className="mx-auto w-full max-w-96">
              <Cover of={e.show} className="mx-auto w-full rounded-surface shadow-3 max-lg:max-w-72" />
              <h1 className={`${serif} mt-6 text-[1.5rem] leading-[1.18]`}>{e.title}</h1>
              <p className="mt-1.5 text-body text-default">{e.show.name}</p>
              <Track at={e.at!} className="mt-6" />
              <p className="mt-2 flex justify-between text-meta text-default tabular-nums">
                <span>{clock(at)}</span>
                <span>−{clock(length - at)}</span>
              </p>
              <div className="mt-3 grid grid-cols-5 place-items-center">
                <button type="button" className="size-11 cursor-pointer text-body text-strong">
                  1×
                </button>
                <button
                  type="button"
                  aria-label="Indietro di 15 secondi"
                  className="size-11 cursor-pointer text-body text-strong"
                >
                  −15
                </button>
                <PlayRound big on title={e.title} />
                <button
                  type="button"
                  aria-label="Avanti di 30 secondi"
                  className="size-11 cursor-pointer text-body text-strong"
                >
                  +30
                </button>
                <button
                  type="button"
                  aria-label="Segna questo momento"
                  className="grid size-11 cursor-pointer place-items-center text-strong"
                >
                  <Icon name="bookmark" />
                </button>
              </div>
            </div>
            <div className="flex flex-col gap-5 max-lg:border-t max-lg:border-soft max-lg:pt-6 lg:gap-7">
              {said.map((line, i) => (
                <p
                  key={line}
                  aria-current={i === 2 ? 'true' : undefined}
                  className={`font-serif text-[1.25rem] leading-[1.4] lg:text-[1.75rem] ${i === 2 ? 'text-strong' : 'text-default opacity-55'}`}
                >
                  {line}
                </p>
              ))}
            </div>
          </div>
        </main>
      </Frame>
    )
  },
}
