import type { Meta, StoryObj } from '@storybook/react-vite'
import type { ReactNode } from 'react'
import type { Item } from '../api'
import { it as words } from '../i18n/words'
import { ArticleView } from '../reader/ArticleView'
import { ItemRow } from '../reader/ItemRow'
import { ListHeader } from '../reader/ListHeader'
import { Sidebar } from '../reader/Sidebar'
import { Icon } from '../ui'
import { article, items, labels, NOW, sources, talked } from './api-fixtures'

// Proposals for the player of a podcast that goes on while the person reads something else (issue 126). Each shows the
// same moment: an episode is playing and another article is open. The last story is what all three share: the episode's
// own page, and how a list says how much of an episode is left. Shots: `make proposal-shots NAME=podcast`.
const meta: Meta = { title: 'Proposals/podcast', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}

const episode = {
  title: 'Il teorema dei quattro colori, raccontato da chi l’ha dimostrato',
  source: 'Voci dal laboratorio',
}

/** The reader with an article open; foot is what lies under everything, aside what the sidebar ends with. */
function Scene({
  children,
  foot,
  aside,
  open,
}: {
  children?: ReactNode
  foot?: ReactNode
  aside?: ReactNode
  open?: ReactNode
}) {
  return (
    <div className="flex h-dvh flex-col bg-canvas">
      <div className="flex min-h-0 flex-1">
        <aside className="hidden w-60 shrink-0 flex-col border-r border-default lg:flex">
          <div className="min-h-0 flex-1">
            <Sidebar
              words={words}
              me={{ email: 'ada@example.com', name: 'Ada' }}
              version="0.5.0"
              place={{ show: 'all' }}
              sources={sources.slice(0, aside ? 2 : 4)}
              labels={aside ? [] : labels}
              talked={[]}
              watchers={[]}
              onPlace={nothing}
              onNewWatcher={nothing}
              onMemory={nothing}
              onStatsPage={nothing}
              onGalaxyPage={nothing}
              onSourcesPage={nothing}
              onRoutesPage={nothing}
              onSearch={nothing}
              onAdd={nothing}
              onSettings={nothing}
            />
          </div>
          {aside}
        </aside>
        <section className="hidden min-w-0 flex-1 overflow-hidden border-r border-default lg:block">
          <ListHeader
            help="deciding"
            words={words}
            title={words.everything}
            count={0}
            typed=""
            canAsk
            asking={false}
            onTyped={nothing}
            onAsk={nothing}
            onMenu={nothing}
          >
            {talked.length > 0 && null}
          </ListHeader>
          <ul className="px-1">
            {items.map((x, i) => (
              <ItemRow key={x.id} item={x} words={words} lang="it" active={i === 0} now={NOW} onOpen={nothing} />
            ))}
          </ul>
        </section>
        <article className="min-w-0 overflow-y-auto bg-surface max-lg:flex-1 lg:w-[36rem]">
          {open ?? <Reading />}
        </article>
      </div>
      {foot}
      {children}
    </div>
  )
}

function Reading({ item = article }: { item?: Item }) {
  return (
    <ArticleView
      words={words}
      item={item}
      lang="it"
      labels={[]}
      ai={false}
      similar={[]}
      onSummarise={nothing}
      onAbout={nothing}
      onOpen={nothing}
      onBack={nothing}
      onPatch={nothing}
      onLabel={nothing}
      onRemoveAILabels={nothing}
      onKeep={nothing}
      onMark={nothing}
      onMarkNote={nothing}
      onUnmark={nothing}
      onLater={nothing}
      onNext={nothing}
    />
  )
}

function Key({ label, children, className = '' }: { label: string; children: ReactNode; className?: string }) {
  return (
    <button
      type="button"
      aria-label={label}
      data-tip={label}
      className={`grid h-9 min-w-9 cursor-pointer place-items-center rounded-full px-1.5 text-meta tabular-nums text-default hover:bg-hover max-lg:h-11 max-lg:min-w-11 ${className}`}
    >
      {children}
    </button>
  )
}

function Play({ big = false }: { big?: boolean }) {
  return (
    <button
      type="button"
      aria-label="Pausa"
      className={`grid shrink-0 cursor-pointer place-items-center rounded-full bg-accent text-on-accent ${big ? 'size-14' : 'size-9 max-lg:size-11'}`}
    >
      <Icon name="pause" size={big ? 'lg' : 'sm'} className="fill-current" />
    </button>
  )
}

const Back = () => <Key label="Indietro di 15 secondi">−15</Key>
const On = () => <Key label="Avanti di 30 secondi">+30</Key>
const Speed = () => <Key label="Velocità: 1,2×">1,2×</Key>
const Close = () => (
  <Key label="Chiudi il lettore">
    <Icon name="x" />
  </Key>
)

/** How far the episode is; thin where it only says so. */
function Line({ thin = false, className = '' }: { thin?: boolean; className?: string }) {
  return (
    <span
      role="img"
      aria-label="31:20 di 54:10"
      className={`relative block rounded-full bg-sunken ${thin ? 'h-0.5' : 'h-1.5'} ${className}`}
    >
      <span className="absolute inset-y-0 left-0 w-[58%] rounded-full bg-accent" />
      {!thin && (
        <span className="absolute top-1/2 left-[58%] size-3.5 -translate-1/2 rounded-full border-2 border-accent bg-surface" />
      )}
    </span>
  )
}

function Name({ className = '' }: { className?: string }) {
  return (
    <button type="button" className={`min-w-0 cursor-pointer text-left ${className}`}>
      <span className="block truncate text-body font-medium text-strong">{episode.title}</span>
      <span className="block truncate text-meta text-muted">{episode.source}</span>
    </button>
  )
}

/** On a phone, above the article's bar: the episode, a pause and a skip. A tap opens its page. */
function PhonePill() {
  return (
    <div className="fixed inset-x-4 bottom-[5.25rem] z-bar mx-auto max-w-[28rem] overflow-hidden rounded-full border border-soft bg-pop shadow-3 lg:hidden">
      <div className="flex items-center gap-1 py-1.5 ps-5 pe-1.5">
        <Name className="flex-1" />
        <On />
        <Play />
      </div>
      <Line thin className="absolute! inset-x-6 bottom-0" />
    </div>
  )
}

/* A · Sotto la pagina (recommended). One quiet bar as wide as the window, under everything, only while there is an
   episode. Every control is in view and nothing of the page is covered. On a phone it is a pill above the article's
   bar, or above the tab bar in a list. */
export const ASottoLaPagina: StoryObj = {
  render: () => (
    <Scene
      foot={
        <div className="hidden h-16 shrink-0 items-center gap-4 border-t border-default bg-surface px-4 lg:flex">
          <div className="flex items-center gap-1">
            <Back />
            <Play />
            <On />
          </div>
          <Name className="w-72" />
          <span className="text-meta text-muted tabular-nums">31:20</span>
          <Line className="flex-1" />
          <span className="text-meta text-muted tabular-nums">−22:50</span>
          <div className="flex items-center gap-1">
            <Speed />
            <Close />
          </div>
        </div>
      }
    >
      <PhonePill />
    </Scene>
  ),
}

/* B · Nella barra. The episode lives where the places are: a card at the foot of the sidebar, always in the same corner,
   and the reading columns do not change by a pixel. With the sidebar folded it is only the button with its ring. On a
   phone it is a round button with a ring, in a corner above the article's bar. */
export const BNellaBarra: StoryObj = {
  render: () => (
    <Scene
      aside={
        <div className="m-3 flex flex-col gap-2 rounded-card border border-default bg-surface p-3 shadow-1">
          <div className="flex items-start gap-1">
            <Name className="flex-1" />
            <Close />
          </div>
          <Line />
          <p className="flex justify-between text-hint text-muted tabular-nums">
            <span>31:20</span>
            <span>−22:50</span>
          </p>
          <div className="flex items-center justify-between">
            <Back />
            <Play />
            <On />
            <Speed />
          </div>
        </div>
      }
    >
      <div className="fixed right-4 bottom-[5.5rem] z-bar lg:hidden">
        <button
          type="button"
          aria-label="Pausa"
          className="relative grid size-14 cursor-pointer place-items-center rounded-full bg-pop text-accent shadow-3"
        >
          <svg viewBox="0 0 56 56" aria-hidden="true" className="absolute inset-0 -rotate-90 fill-none stroke-[3]">
            <circle cx="28" cy="28" r="26" className="stroke-(--ot-border)" />
            <circle cx="28" cy="28" r="26" pathLength="100" strokeDasharray="58 100" className="stroke-current" />
          </svg>
          <Icon name="pause" size="md" className="fill-current" />
        </button>
      </div>
    </Scene>
  ),
}

/* C · L'isola. A small card that floats over the article's corner, like a call in progress: it can be moved to another
   corner, and it covers a little of the page. On a phone it is the same card above the
   article's bar. */
export const CLIsola: StoryObj = {
  render: () => (
    <Scene>
      <div className="fixed right-6 bottom-6 z-bar flex w-96 flex-col gap-3 rounded-card border border-soft bg-pop p-4 shadow-3 max-lg:inset-x-4 max-lg:bottom-24 max-lg:w-auto">
        <div className="flex items-start gap-3">
          <span className="grid size-11 shrink-0 place-items-center rounded-control bg-accent-soft text-accent">
            <Icon name="headphones" size="md" />
          </span>
          <Name className="flex-1" />
          <Close />
        </div>
        <Line />
        <div className="flex items-center justify-between">
          <span className="text-meta text-muted tabular-nums">31:20</span>
          <div className="flex items-center gap-1">
            <Back />
            <Play />
            <On />
            <Speed />
          </div>
          <span className="text-meta text-muted tabular-nums">−22:50</span>
        </div>
      </div>
    </Scene>
  ),
}

/* What all three share. The episode's own page has the whole player in place of the browser's grey one; the lists say how
   long an episode is, or how much is left, with headphones instead of the minutes to read. */
export const NellEpisodio: StoryObj = {
  render: () => (
    <div className="min-h-dvh bg-surface">
      <div className="mx-auto flex max-w-[38rem] flex-col px-5 pt-16 lg:px-8">
        <p className="text-meta text-muted">{episode.source} — 20 dicembre 2026</p>
        <h1 className="mt-4 font-serif text-[1.875rem] leading-[1.12] tracking-[-0.015em] text-strong lg:text-[2.375rem]">
          {episode.title}
        </h1>
        <div className="mt-8 flex flex-col gap-4 rounded-card bg-sunken p-5">
          <div className="flex flex-col gap-2">
            <Line className="bg-border-default!" />
            <p className="flex justify-between text-meta text-muted tabular-nums">
              <span>31:20</span>
              <span>−22:50</span>
            </p>
          </div>
          <div className="grid grid-cols-[1fr_auto_1fr] items-center">
            <span />
            <div className="flex items-center gap-3">
              <Back />
              <Play big />
              <On />
            </div>
            <span className="justify-self-end">
              <Speed />
            </span>
          </div>
        </div>
        <p className="mt-8 font-serif text-[1.125rem] leading-[1.7] text-default">
          In questa puntata parliamo di mappe, colori e dimostrazioni con chi le ha scritte, e di cosa vuol dire capire
          una prova che nessuno può controllare a mano.
        </p>
        <ul className="mt-10 border-t border-default pt-4" aria-label="In una lista">
          {[
            { title: episode.title, left: 'restano 23 min', part: true },
            { title: 'Come si misura un terremoto', left: '48 min', part: false },
          ].map((x) => (
            <li key={x.title} className="flex flex-col gap-1 rounded-card px-3 py-3">
              <span className="flex items-center gap-2 text-meta text-muted">
                <Icon name="headphones" size="xs" className={x.part ? 'text-accent' : ''} />
                {episode.source} · {x.left}
              </span>
              <span className="text-body font-medium text-strong">{x.title}</span>
            </li>
          ))}
        </ul>
      </div>
    </div>
  ),
}
