import type { Meta, StoryObj } from '@storybook/react-vite'
import type { ReactNode } from 'react'
import { Icon, type Hue, type IconName } from '../ui'

// Proposals for Read on a phone (OpenSpec change phone-frame). Today a phone gets the computer's page made narrow: no
// tab bar, the sidebar is a drawer behind the logo, four rows of chrome (title, search, pills, the five's header) before
// the first article, the article's actions are four unlabelled icons at the top, and nothing works offline or from the
// phone's share menu. OpenTodo's phone (web/src/phone, app/TabBar.tsx) has a floating tab bar, a round add button, a
// large title, at most two rows of chrome above the first row, swipes on rows, sheets, haptics; its Android and iOS
// shells (mobile/) host that web app and add what only an app can do. Each proposal is a home (your five) and an
// article; the last story is what all three share from the phone's own menus. Shots: `make proposal-shots NAME=mobile`.
const meta: Meta = { title: 'Proposals/mobile', parameters: { layout: 'fullscreen' } }
export default meta

type Pick = { source: string; hue: Hue; title: string; minutes: number; why: string; icon: IconName; done?: boolean }

const picks: Pick[] = [
  {
    source: 'Il Post',
    hue: 'orange',
    title: 'Il governo ha approvato il decreto sulle bollette',
    minutes: 4,
    why: 'Ne parlano 5 delle tue fonti',
    icon: 'newspaper',
    done: true,
  },
  {
    source: 'Quanta Magazine',
    hue: 'violet',
    title: 'Una nuova dimostrazione del teorema dei quattro colori',
    minutes: 11,
    why: 'Leggi quasi tutto di Quanta',
    icon: 'heart',
  },
  {
    source: 'SQLite News',
    hue: 'teal',
    title: 'SQLite 3.52 porta le colonne generate negli indici',
    minutes: 6,
    why: 'Riprende «SQLite in production», che hai conservato',
    icon: 'library',
  },
  {
    source: 'Valigia Blu',
    hue: 'blue',
    title: 'Cosa cambia con la legge europea sull’intelligenza artificiale',
    minutes: 9,
    why: 'La tua regola «intelligenza artificiale»',
    icon: 'layers',
  },
  {
    source: 'Field Notes',
    hue: 'green',
    title: 'Leggere meno, ricordare di più',
    minutes: 8,
    why: 'Recente, da una fonte che apri spesso',
    icon: 'clock',
  },
]

const paragraphs = [
  'Nel 1976 Kenneth Appel e Wolfgang Haken dimostrarono che bastano quattro colori per colorare qualunque mappa, ma la loro prova richiedeva più di mille ore di calcolo e nessuno poteva controllarla a mano.',
  'La nuova dimostrazione è più corta: riduce i casi da controllare da quasi duemila a poche centinaia, e un assistente di prova li verifica in un pomeriggio.',
  'Per i matematici non cambia il risultato, ma cambia cosa vuol dire averlo capito.',
]

/** The phone: 390 px wide on any screen, so the computer-width shots show the same phone in the middle. */
function Phone({ children, className = 'bg-canvas' }: { children: ReactNode; className?: string }) {
  return (
    <div className="min-h-dvh bg-sunken">
      <div className={`relative mx-auto h-dvh max-w-[390px] overflow-hidden ${className}`}>{children}</div>
    </div>
  )
}

function Dot({ hue }: { hue: Hue }) {
  return <span aria-hidden="true" data-hue={hue} className="size-2 shrink-0 rounded-full bg-hue-solid" />
}

function Progress({ of = 5, done = 1 }: { of?: number; done?: number }) {
  return (
    <span role="img" aria-label={`${done} di ${of} letti`} className="flex gap-1">
      {Array.from({ length: of }, (_, i) => (
        <span key={i} className={`h-1.5 w-5 rounded-full ${i < done ? 'bg-accent' : 'bg-sunken'}`} />
      ))}
    </span>
  )
}

/** What a gesture does, written where the finger goes: the in-app explanation every proposal keeps. */
function Hint({ icon, children, className = '' }: { icon: IconName; children: ReactNode; className?: string }) {
  return (
    <span
      className={`inline-flex items-center gap-1.5 rounded-full bg-pop px-2.5 py-1 text-hint text-default shadow-2 ${className}`}
    >
      <Icon name={icon} size="xs" />
      {children}
    </span>
  )
}

/* ─── A · Come OpenTodo (recommended) ─────────────────────────────────────────────────────────────────────────────
   OpenTodo's phone, made Read's. A floating tab bar with four places (Oggi, Tutto, Memoria, Fonti) and a round button
   that asks or searches what you follow. A large title and one line under it, then the five: two rows of chrome at
   most, as OpenTodo's interface budget asks. Rows swipe as in OpenTodo (right: più tardi, left: salta), a hold opens
   a preview. The article keeps its quiet page; its actions move to a bar under the thumb, with their words, and a
   thin line at the top says how far you are. Swipe from the left edge to go back, with a haptic tick. */

const tabs: { icon: IconName; label: string; current?: boolean; dot?: boolean }[] = [
  { icon: 'sparkles', label: 'Oggi', current: true },
  { icon: 'newspaper', label: 'Tutto', dot: true },
  { icon: 'library', label: 'Memoria' },
  { icon: 'rss', label: 'Fonti' },
]

function TabBar() {
  return (
    <div className="absolute inset-x-0 bottom-0 z-bar flex items-end gap-3 px-4 pb-6">
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-x-0 bottom-0 h-32 bg-linear-to-t from-canvas via-canvas/80 to-transparent"
      />
      <nav
        aria-label="Posti"
        className="relative flex flex-1 items-center justify-around rounded-full border border-soft bg-pop p-1 shadow-3"
      >
        {tabs.map((t) => (
          <span
            key={t.label}
            aria-current={t.current ? 'page' : undefined}
            className={`relative flex h-12 flex-1 flex-col items-center justify-center gap-0.5 rounded-full text-hint ${t.current ? 'bg-raised text-accent shadow-2' : 'text-muted'}`}
          >
            <Icon name={t.icon} size="md" />
            {t.label}
            {t.dot && (
              <span
                aria-hidden="true"
                className="absolute top-2 right-[calc(50%-14px)] size-1.5 rounded-full bg-accent"
              />
            )}
          </span>
        ))}
      </nav>
      <button
        type="button"
        aria-label="Chiedi o cerca"
        className="relative grid size-14 shrink-0 place-items-center rounded-full bg-accent text-on-accent shadow-3"
      >
        <Icon name="search" size="md" />
      </button>
    </div>
  )
}

function PickRow({ p, n, swiped }: { p: Pick; n: number; swiped?: boolean }) {
  if (p.done)
    return (
      <li className="flex items-center gap-3 px-4 py-2 text-meta text-muted">
        <span className="grid size-6 place-items-center rounded-full bg-success-soft text-on-success-soft">
          <Icon name="check" size="xs" />
        </span>
        <span className="truncate">{p.title}</span>
      </li>
    )
  const row = (
    <div className="flex gap-3 bg-surface px-4 py-3.5">
      <span className="w-5 pt-0.5 font-serif text-[1.375rem] leading-none text-faint tabular-nums">{n}</span>
      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <span className="flex items-center gap-2 text-meta text-muted">
          <Dot hue={p.hue} />
          <span className="text-default">{p.source}</span>
          <span aria-hidden="true">·</span>
          {p.minutes} min
        </span>
        <span className="text-[1.0625rem] leading-[1.35] font-semibold text-strong">{p.title}</span>
        <span className="flex items-center gap-1.5 text-meta text-accent">
          <Icon name={p.icon} size="xs" />
          {p.why}
        </span>
      </div>
    </div>
  )
  if (!swiped) return <li className="overflow-hidden rounded-surface border border-default">{row}</li>
  return (
    <li className="relative overflow-hidden rounded-surface border border-default bg-info-soft">
      <span className="absolute inset-y-0 left-0 flex w-28 flex-col items-center justify-center gap-1 text-meta font-medium text-on-info-soft">
        <Icon name="clock" />
        Stasera
      </span>
      <div className="translate-x-28 shadow-3">{row}</div>
    </li>
  )
}

function AToday() {
  return (
    <Phone>
      <header className="flex flex-col gap-1 px-4 pt-14">
        <span className="flex items-center gap-2 text-meta font-medium tracking-wide text-muted uppercase">
          <img src="/icon.svg" alt="" width={18} height={18} />
          Lunedì 21 dicembre
        </span>
        <h1 className="font-serif text-[2.25rem] leading-[1.1] tracking-[-0.015em] text-strong">I tuoi 5</h1>
        <span className="flex items-center gap-3 pt-1 text-meta text-muted">
          <Progress />1 di 5 · ancora 34 min
        </span>
      </header>
      <ol className="flex flex-col gap-2.5 px-3 pt-5 pb-40">
        {picks.map((p, i) => (
          <PickRow key={p.title} p={p} n={i + 1} swiped={i === 2} />
        ))}
        <li className="flex justify-center pt-2">
          <Hint icon="arrow-right">Scorri a destra: più tardi. A sinistra: salta</Hint>
        </li>
      </ol>
      <TabBar />
    </Phone>
  )
}

function ActionBar({ items }: { items: { icon: IconName; label: string; on?: boolean }[] }) {
  return (
    <div className="absolute inset-x-0 bottom-0 z-bar px-4 pb-6">
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-x-0 bottom-0 h-28 bg-linear-to-t from-canvas to-transparent"
      />
      <div className="relative flex items-center justify-around rounded-full border border-soft bg-pop p-1 shadow-3">
        {items.map((a) => (
          <span
            key={a.label}
            className={`flex h-12 flex-1 flex-col items-center justify-center gap-0.5 rounded-full text-hint ${a.on ? 'bg-accent-soft text-accent' : 'text-muted'}`}
          >
            <Icon name={a.icon} size="md" />
            {a.label}
          </span>
        ))}
      </div>
    </div>
  )
}

function ArticleBody({ children }: { children?: ReactNode }) {
  return (
    <article className="flex flex-col gap-4 px-5">
      <span className="flex items-center gap-2 text-meta text-muted">
        <Dot hue="violet" />
        <span className="text-default">Quanta Magazine</span>
        <span aria-hidden="true">·</span>11 min
      </span>
      <h1 className="font-serif text-[1.875rem] leading-[1.15] tracking-[-0.015em] text-strong">
        Una nuova dimostrazione del teorema dei quattro colori
      </h1>
      {children}
      {paragraphs.map((t, i) => (
        <p key={i} className="font-serif text-[1.1875rem] leading-[1.6] text-default">
          {i === 1 ? (
            <>
              La nuova dimostrazione è più corta:{' '}
              <mark className="rounded-chip bg-highlight px-0.5 text-on-highlight">
                riduce i casi da controllare da quasi duemila a poche centinaia
              </mark>
              , e un assistente di prova li verifica in un pomeriggio.
            </>
          ) : (
            t
          )}
        </p>
      ))}
    </article>
  )
}

function AArticle() {
  return (
    <Phone>
      <div className="absolute inset-x-0 top-0 z-bar h-0.5 bg-sunken">
        <div className="h-full w-[38%] bg-accent" />
      </div>
      <div className="flex items-center gap-2 px-2 pt-10 pb-3 text-meta text-muted">
        <span className="grid size-11 place-items-center text-default">
          <Icon name="arrow-left" />
        </span>
        I tuoi 5 · 2 di 5
        <span className="ml-auto grid size-11 place-items-center">
          <Icon name="ellipsis" />
        </span>
      </div>
      <ArticleBody />
      <div className="absolute bottom-32 left-2 z-bar">
        <Hint icon="arrow-left">Dal bordo: indietro</Hint>
      </div>
      <ActionBar
        items={[
          { icon: 'bookmark', label: 'Conserva', on: true },
          { icon: 'highlighter', label: 'Evidenzia' },
          { icon: 'clock', label: 'Più tardi' },
          { icon: 'arrow-right', label: 'Prossimo' },
        ]}
      />
    </Phone>
  )
}

/* ─── B · La pila ─────────────────────────────────────────────────────────────────────────────────────────────────
   The bold one. The five are a stack of cards that fill the screen, one decision at a time: up to read, right for
   later, left to skip, a long press to keep it without reading. The card says why it is here in one big sentence.
   No tab bar: one small pill at the bottom switches between the stack, Memoria and asking. Reading, the card grows
   into the page and its actions sit on a rail at the right edge, where the thumb rests. Fast and a little game-like;
   it hides the long list, which stays one tap away under "Il resto". */

function StackCard({ p, depth }: { p: Pick; depth: number }) {
  const shift = ['', 'translate-y-3 scale-[0.96] opacity-70', 'translate-y-6 scale-[0.92] opacity-40'][depth]
  return (
    <div
      className={`absolute inset-x-4 top-0 flex h-[30rem] flex-col gap-4 rounded-[1.5rem] border border-default bg-surface p-6 shadow-3 ${shift}`}
      style={{ zIndex: 10 - depth }}
    >
      <span className="flex items-center gap-2 text-meta text-muted">
        <Dot hue={p.hue} />
        <span className="text-default">{p.source}</span>
        <span aria-hidden="true">·</span>
        {p.minutes} min
      </span>
      <span className="font-serif text-[1.875rem] leading-[1.15] tracking-[-0.015em] text-strong">{p.title}</span>
      <span className="text-body text-muted">
        Più corta di quella del 1976, e controllata da un computer in poche ore. Cosa cambia per chi studia matematica.
      </span>
      <span className="mt-auto flex items-start gap-2 rounded-card bg-accent-soft p-3 text-body text-on-accent-soft">
        <Icon name={p.icon} size="sm" />
        <span>
          <strong className="font-semibold">Perché è qui:</strong> {p.why}.
        </span>
      </span>
    </div>
  )
}

function BToday() {
  return (
    <Phone>
      <header className="flex items-end justify-between px-5 pt-14 pb-5">
        <div className="flex flex-col gap-1">
          <span className="text-meta font-medium tracking-wide text-muted uppercase">Lunedì 21</span>
          <h1 className="font-serif text-[2rem] leading-none text-strong">2 di 5</h1>
        </div>
        <Progress done={1} />
      </header>
      <div className="relative h-[33rem]">
        <StackCard p={picks[3]} depth={2} />
        <StackCard p={picks[2]} depth={1} />
        <StackCard p={picks[1]} depth={0} />
      </div>
      <div className="flex items-center justify-between px-6 text-hint text-muted">
        <span className="flex items-center gap-1">
          <Icon name="arrow-left" size="xs" />
          Salta
        </span>
        <span className="flex items-center gap-1">
          <Icon name="book-open" size="xs" />
          Su: leggi · tieni premuto: conserva
        </span>
        <span className="flex items-center gap-1">
          Più tardi
          <Icon name="arrow-right" size="xs" />
        </span>
      </div>
      <nav
        aria-label="Posti"
        className="absolute bottom-6 left-1/2 z-bar flex -translate-x-1/2 items-center gap-1 rounded-full border border-soft bg-pop p-1 shadow-3"
      >
        <span className="flex h-10 items-center gap-1.5 rounded-full bg-accent px-4 whitespace-nowrap text-meta font-medium text-on-accent">
          <Icon name="layers" size="sm" />I 5
        </span>
        <span className="flex h-10 items-center gap-1.5 px-3 text-meta whitespace-nowrap text-muted">
          <Icon name="list" size="sm" />
          Il resto
        </span>
        <button type="button" className="grid size-10 place-items-center text-muted" aria-label="Memoria">
          <Icon name="library" size="sm" />
        </button>
        <button type="button" className="grid size-10 place-items-center text-muted" aria-label="Chiedi">
          <Icon name="search" size="sm" />
        </button>
      </nav>
    </Phone>
  )
}

function BArticle() {
  return (
    <Phone>
      <div className="mx-2 mt-10 rounded-t-[1.5rem] border border-b-0 border-default bg-surface pt-3 pb-40 shadow-3">
        <span aria-hidden="true" className="mx-auto mb-4 block h-1 w-10 rounded-full bg-sunken" />
        <ArticleBody />
      </div>
      <div className="absolute top-1/3 right-2 z-bar flex flex-col gap-2 rounded-full border border-soft bg-pop p-1 shadow-3">
        {(
          [
            ['bookmark', 'Conserva', true],
            ['highlighter', 'Evidenzia', false],
            ['clock', 'Più tardi', false],
            ['external-link', 'Apri', false],
          ] as [IconName, string, boolean][]
        ).map(([icon, label, on]) => (
          <button
            type="button"
            key={label}
            aria-label={label}
            aria-pressed={on}
            className={`grid size-11 place-items-center rounded-full ${on ? 'bg-accent text-on-accent' : 'text-muted'}`}
          >
            <Icon name={icon} />
          </button>
        ))}
      </div>
      <div className="absolute inset-x-0 bottom-6 z-bar flex justify-center">
        <Hint icon="arrow-left">Trascina giù per tornare alla pila</Hint>
      </div>
    </Phone>
  )
}

/* ─── C · Sotto il pollice ────────────────────────────────────────────────────────────────────────────────────────
   Everything you touch is in the lower half. The top is only for reading: the date and the five's sentence, large.
   At the bottom one bar holds the places as a row of words and, under them, a field that asks or searches what you
   follow ("Cosa so di…?"), always there, like a chat. Reading, the next of the five peeks from the bottom: pull it up
   to go on, so the five read as one stream with an end. Experimental; furthest from OpenTodo. */

function CToday() {
  return (
    <Phone>
      <header className="flex flex-col gap-2 px-5 pt-16">
        <span className="text-meta font-medium tracking-wide text-muted uppercase">Lunedì 21 dicembre</span>
        <h1 className="font-serif text-[2.5rem] leading-[1.05] tracking-[-0.02em] text-strong">
          Stanotte 48 articoli. Te ne bastano 5.
        </h1>
        <span className="flex items-center gap-3 text-meta text-muted">
          <Progress />
          ancora 34 minuti
        </span>
      </header>
      <ol className="flex flex-col px-5 pt-6 pb-48">
        {picks.map((p, i) => (
          <li key={p.title} className="flex gap-3 border-b border-soft py-3">
            <span
              className={`w-5 font-serif text-[1.25rem] leading-none tabular-nums ${p.done ? 'text-accent' : 'text-faint'}`}
            >
              {p.done ? <Icon name="check" size="sm" /> : i + 1}
            </span>
            <span className="flex min-w-0 flex-col gap-0.5">
              <span
                className={`text-[1.0625rem] leading-[1.35] font-semibold ${p.done ? 'text-muted line-through' : 'text-strong'}`}
              >
                {p.title}
              </span>
              <span className="flex items-center gap-2 text-meta text-muted">
                <Dot hue={p.hue} />
                {p.source} · {p.minutes} min
              </span>
            </span>
          </li>
        ))}
      </ol>
      <div className="absolute inset-x-0 bottom-0 z-bar flex flex-col gap-2 border-t border-soft bg-pop px-3 pt-2 pb-6 shadow-3">
        <nav aria-label="Posti" className="flex gap-1 overflow-hidden text-meta">
          {['Oggi', 'Tutto', 'Più tardi', 'Memoria', 'Fonti'].map((t, i) => (
            <span
              key={t}
              className={`rounded-full px-3 py-2 ${i === 0 ? 'bg-accent-soft font-medium text-accent' : 'text-muted'}`}
            >
              {t}
            </span>
          ))}
        </nav>
        <span className="flex h-12 items-center gap-2 rounded-full border border-input bg-surface px-4 text-body text-muted">
          <Icon name="sparkles" size="sm" />
          Chiedi o cerca: «cosa so di SQLite?»
        </span>
      </div>
    </Phone>
  )
}

function CArticle() {
  return (
    <Phone>
      <div className="flex items-center gap-3 px-5 pt-12 pb-4 text-meta text-muted">
        <Progress done={1} />2 di 5
      </div>
      <ArticleBody />
      <div className="absolute inset-x-0 bottom-0 z-bar flex flex-col gap-2 rounded-t-[1.25rem] border border-b-0 border-soft bg-pop px-4 pt-2 pb-6 shadow-3">
        <span aria-hidden="true" className="mx-auto block h-1 w-10 rounded-full bg-sunken" />
        <span className="flex items-center gap-2 text-hint text-muted uppercase">
          <Icon name="arrow-right" size="xs" />
          Tira su per il prossimo · 3 di 5
        </span>
        <span className="text-body font-semibold text-strong">{picks[2].title}</span>
        <div className="flex gap-2 pt-1">
          {(
            [
              ['bookmark', 'Conserva'],
              ['highlighter', 'Evidenzia'],
              ['clock', 'Più tardi'],
            ] as [IconName, string][]
          ).map(([icon, label]) => (
            <span
              key={label}
              className="flex h-10 items-center gap-1.5 rounded-full bg-sunken px-3 text-meta text-default"
            >
              <Icon name={icon} size="sm" />
              {label}
            </span>
          ))}
        </div>
      </div>
    </Phone>
  )
}

/* ─── Shared by all three: what the phone itself gives ────────────────────────────────────────────────────────────
   Read becomes an installable app that works offline (the five and everything kept are on the phone), and it appears
   in the phone's share menu: a page shared from the browser or a newsletter can be kept, followed as a source, or
   asked about. Then, as in OpenTodo, thin Android and iOS apps host this same web app and add what only an app can do:
   a morning notification ("I tuoi 5 sono pronti"), a widget with the five, the share menu as a native sheet. */

function Shared() {
  return (
    <Phone className="bg-scrim">
      <div aria-hidden="true" className="px-4 pt-14">
        <div className="rounded-surface bg-surface p-4">
          <span className="text-meta text-muted">ilpost.it</span>
          <p className="pt-1 font-serif text-[1.25rem] leading-[1.25] text-strong">
            Come funziona il nuovo sistema elettorale, spiegato bene
          </p>
        </div>
      </div>
      <div className="absolute inset-x-0 bottom-0 z-bar flex flex-col gap-3 rounded-t-[1.5rem] bg-pop px-4 pt-3 pb-8 shadow-3">
        <span aria-hidden="true" className="mx-auto block h-1 w-10 rounded-full bg-sunken" />
        <span className="flex items-center gap-3">
          <img src="/icon.svg" alt="" width={36} height={36} />
          <span className="flex flex-col">
            <span className="text-title text-strong">Condividi con Read</span>
            <span className="text-meta text-muted">Da qualunque app: il browser, la posta, un messaggio</span>
          </span>
        </span>
        {(
          [
            ['bookmark', 'Conserva questa pagina', 'Il testo intero resta nella tua memoria, anche offline'],
            ['rss', 'Segui ilpost.it', 'Trovo il suo feed e ti mostro cosa scrive prima di seguirlo'],
            ['clock', 'Leggila stasera', 'Torna tra i tuoi 5 alle 21'],
            ['sparkles', 'Cosa so già di questo?', 'Quello che hai conservato sullo stesso argomento'],
          ] as [IconName, string, string][]
        ).map(([icon, title, sub]) => (
          <span key={title} className="flex items-center gap-3 rounded-surface border border-soft bg-surface p-3">
            <span className="grid size-10 shrink-0 place-items-center rounded-full bg-accent-soft text-accent">
              <Icon name={icon} />
            </span>
            <span className="flex min-w-0 flex-col">
              <span className="text-body font-medium text-strong">{title}</span>
              <span className="text-meta text-muted">{sub}</span>
            </span>
          </span>
        ))}
        <span className="flex items-center justify-center gap-2 pt-1 text-meta text-muted">
          <Icon name="download" size="xs" />I tuoi 5 e la memoria sono sul telefono: si leggono anche senza rete
        </span>
      </div>
    </Phone>
  )
}

export const AComeOpenTodoOggi: StoryObj = { name: 'A · Come OpenTodo · Oggi', render: () => <AToday /> }
export const AComeOpenTodoArticolo: StoryObj = { name: 'A · Come OpenTodo · Articolo', render: () => <AArticle /> }
export const BLaPilaOggi: StoryObj = { name: 'B · La pila · Oggi', render: () => <BToday /> }
export const BLaPilaArticolo: StoryObj = { name: 'B · La pila · Articolo', render: () => <BArticle /> }
export const CSottoIlPolliceOggi: StoryObj = { name: 'C · Sotto il pollice · Oggi', render: () => <CToday /> }
export const CSottoIlPolliceArticolo: StoryObj = { name: 'C · Sotto il pollice · Articolo', render: () => <CArticle /> }
export const InTutteDalTelefono: StoryObj = { name: 'In tutte · Dal telefono', render: () => <Shared /> }
