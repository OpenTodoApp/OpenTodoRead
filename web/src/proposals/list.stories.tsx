import type { Meta, StoryObj } from '@storybook/react-vite'
import { Button, Icon, type Hue } from '../ui'
import { stories } from './fixtures'

// Proposals for a calmer article list: the maintainer found today's list "illeggibile e overwhelming" (an avatar,
// a meta line, a bold title and two lines of text for every article, all the same weight, with no end). One story per
// alternative, each at a phone and a computer width; the sidebar and the article pane stay as they are and are left
// out. Shots: `make proposal-shots NAME=list`.
const meta: Meta = { title: 'Proposals/list', parameters: { layout: 'fullscreen' } }
export default meta

type Row = { source: string; hue: Hue; time: string; title: string; excerpt: string; minutes: number; read?: boolean }

const more: Row[] = [
  {
    source: 'Il Post',
    hue: 'orange',
    time: '06:30',
    title: 'Il governo ha approvato il decreto sulle bollette',
    excerpt: 'Prevede uno sconto per le famiglie con un reddito basso e un tetto ai prezzi del gas fino a marzo.',
    minutes: 4,
  },
  {
    source: 'Field Notes',
    hue: 'teal',
    time: '06:02',
    title: 'Leggere meno, ricordare di più',
    excerpt: 'Un esperimento di un mese con una sola fonte al giorno e un quaderno accanto.',
    minutes: 8,
  },
  {
    source: 'Il Post',
    hue: 'orange',
    time: 'ieri',
    title: 'Come funziona il nuovo sistema di allerta meteo',
    excerpt: 'I messaggi arriveranno a tutti i telefoni in una zona, senza bisogno di app.',
    minutes: 3,
    read: true,
  },
  {
    source: 'Internazionale',
    hue: 'red',
    time: 'ieri',
    title: 'In Cile la siccità ha cambiato le città del nord',
    excerpt: 'Dieci anni senza piogge regolari hanno spinto migliaia di persone verso la costa.',
    minutes: 12,
  },
  {
    source: 'Quanta Magazine',
    hue: 'violet',
    time: 'ieri',
    title: 'Una nuova dimostrazione del teorema dei quattro colori',
    excerpt: 'Più corta di quella del 1976, e controllata da un computer in poche ore.',
    minutes: 11,
  },
  {
    source: 'Il Post',
    hue: 'orange',
    time: 'ieri',
    title: 'Cosa sappiamo dello sciopero dei treni di venerdì',
    excerpt: 'Le fasce garantite, le linee coinvolte e cosa fare con i biglietti già comprati.',
    minutes: 2,
    read: true,
  },
  {
    source: 'The Go Blog',
    hue: 'cyan',
    time: 'mar',
    title: 'Iteratori, un anno dopo',
    excerpt: 'Cosa abbiamo imparato dai pacchetti che li usano, e cosa cambieremo.',
    minutes: 6,
  },
  {
    source: 'Il Post',
    hue: 'orange',
    time: 'mar',
    title: 'Le nuove regole per i monopattini in città',
    excerpt: 'Casco, targa e assicurazione: da quando valgono e chi controlla.',
    minutes: 3,
  },
]
const rows: Row[] = [...stories.map((s) => ({ ...s, read: !s.unread })), ...more]
const total = 42

function Dot({ hue }: { hue: Hue }) {
  return <span aria-hidden="true" data-hue={hue} className="size-2 shrink-0 rounded-full bg-hue-solid" />
}

function Header({ title, children }: { title: string; children?: React.ReactNode }) {
  return (
    <header className="flex flex-col gap-1 px-4 pt-4 pb-3 lg:px-8 lg:pt-8">
      <div className="flex items-center gap-2">
        <Button variant="ghost" size="sm" className="ui-btn--icon -ml-2 lg:hidden" aria-label="Menu">
          <Icon name="menu" />
        </Button>
        <h1 className="text-h1 text-strong">{title}</h1>
        {children}
      </div>
    </header>
  )
}

/* A: Titoli. Only the titles, one line each on a computer, grouped by day, with the source and the time quietly at
   the end. Read titles fade. Many articles in view, but nothing competes with the titles: you scan, you pick. The
   start of the text shows when you open one. */
function Titles() {
  const days: [string, Row[]][] = [
    ['Oggi', rows.filter((r) => /^\d/.test(r.time))],
    ['Ieri', rows.filter((r) => r.time === 'ieri')],
    ['Martedì', rows.filter((r) => r.time === 'mar')],
  ]
  return (
    <div className="min-h-dvh bg-canvas">
      <div className="mx-auto max-w-[46rem]">
        <Header title="Da leggere">
          <span className="mt-1 text-meta text-muted tabular-nums">{total}</span>
        </Header>
        {days.map(([day, list]) => (
          <section key={day} className="px-2 pb-4 lg:px-6" aria-label={day}>
            <h2 className="px-2 pt-2 pb-1 text-hint font-medium tracking-wide text-muted uppercase">{day}</h2>
            <ul>
              {list.map((r) => (
                <li
                  key={r.title}
                  className="flex flex-col gap-0.5 rounded-control px-2 py-2 hover:bg-hover lg:flex-row lg:items-baseline lg:gap-4"
                >
                  <span
                    className={`line-clamp-2 min-w-0 flex-1 text-body lg:truncate ${r.read ? 'text-muted' : 'font-medium text-strong'}`}
                  >
                    {r.title}
                  </span>
                  <span className="flex shrink-0 items-center gap-1.5 text-meta text-muted">
                    <Dot hue={r.hue} />
                    {r.source}
                    <span aria-hidden="true">·</span>
                    <span className="tabular-nums">{r.time}</span>
                  </span>
                </li>
              ))}
            </ul>
          </section>
        ))}
      </div>
    </div>
  )
}

/* B: Per fonte. The list is grouped by source, newest first inside each, and a group shows its three newest titles:
   the rest of a busy source folds into "altri 11". A noisy source no longer buries a quiet one, and the screen holds
   a handful of groups instead of an endless stream. */
function BySource() {
  const groups = new Map<string, Row[]>()
  for (const r of rows) groups.set(r.source, [...(groups.get(r.source) ?? []), r])
  const hidden: Record<string, number> = { 'Il Post': 11, Internazionale: 4, 'Quanta Magazine': 2 }
  return (
    <div className="min-h-dvh bg-canvas">
      <div className="mx-auto max-w-[46rem]">
        <Header title="Da leggere">
          <span className="mt-1 text-meta text-muted tabular-nums">{total}</span>
        </Header>
        <div className="flex flex-col gap-2 px-2 pb-10 lg:px-6">
          {[...groups].map(([source, list]) => (
            <section key={source} aria-label={source} className="flex flex-col">
              <h2 className="flex items-center gap-2 px-2 pt-3 pb-1 text-meta font-medium text-default">
                <Dot hue={list[0].hue} />
                {source}
                <span className="text-muted tabular-nums">{list.length + (hidden[source] ?? 0)}</span>
              </h2>
              <ul>
                {list.slice(0, 3).map((r) => (
                  <li
                    key={r.title}
                    className="flex items-baseline gap-3 rounded-control px-2 py-1.5 ps-6 hover:bg-hover"
                  >
                    <span
                      className={`line-clamp-2 min-w-0 flex-1 text-body ${r.read ? 'text-muted' : 'font-medium text-strong'}`}
                    >
                      {r.title}
                    </span>
                    <span className="shrink-0 text-meta text-muted tabular-nums">{r.time}</span>
                  </li>
                ))}
              </ul>
              {(list.length > 3 || hidden[source]) && (
                <button type="button" className="self-start rounded-control px-2 py-1 ps-6 text-meta text-accent">
                  Altri {list.length - 3 + (hidden[source] ?? 0)}
                </button>
              )}
            </section>
          ))}
        </div>
      </div>
    </div>
  )
}

/* C: Cinque alla volta (recommended). Five articles at a time, with room to read them: the source and the time, the
   title in larger type, and two calm lines of text. After the fifth the list stops and asks: "Hai finito o vuoi
   continuare?". The other 37 stay where they are. Today the five are simply the next ones; later the rules and the
   AI prompt choose them ("i tuoi 5 di oggi"). */
function FiveAtATime() {
  const five = rows.slice(0, 5)
  return (
    <div className="min-h-dvh bg-canvas">
      <div className="mx-auto max-w-[40rem]">
        <Header title="Da leggere">
          <span className="mt-1 text-meta text-muted tabular-nums">5 di {total}</span>
        </Header>
        <ol className="flex flex-col px-4 lg:px-8">
          {five.map((r) => (
            <li key={r.title} className="flex flex-col gap-1.5 border-b border-default py-5 first:pt-2">
              <span className="flex items-center gap-2 text-meta text-muted">
                <Dot hue={r.hue} />
                <span className="text-default">{r.source}</span>
                <span aria-hidden="true">·</span>
                <span className="tabular-nums">{r.time}</span>
                <span aria-hidden="true">·</span>
                <span>{r.minutes} min</span>
              </span>
              <h2 className="text-[1.125rem] leading-[1.35] font-semibold text-strong">{r.title}</h2>
              <p className="line-clamp-2 text-body text-muted">{r.excerpt}</p>
            </li>
          ))}
        </ol>
        <section className="mx-4 my-8 flex flex-col items-center gap-3 text-center lg:mx-8" aria-label="Fine">
          <p className="text-h3 text-strong">Hai finito o vuoi continuare?</p>
          <p className="text-meta text-muted">Gli altri {total - 5} restano qui.</p>
          <div className="flex gap-2">
            <Button variant="secondary">Basta per oggi</Button>
            <Button variant="primary">Altri 5</Button>
          </div>
        </section>
      </div>
    </div>
  )
}

export const A_Titoli: StoryObj = { name: 'A · Titoli', render: () => <Titles /> }
export const B_Per_fonte: StoryObj = { name: 'B · Per fonte', render: () => <BySource /> }
export const C_Cinque_alla_volta: StoryObj = { name: 'C · Cinque alla volta', render: () => <FiveAtATime /> }
