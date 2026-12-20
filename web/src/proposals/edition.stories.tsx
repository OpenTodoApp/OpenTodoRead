import type { Meta, StoryObj } from '@storybook/react-vite'
import { Button, Icon, type Hue } from '../ui'
import { body } from './fixtures'

// Proposals for stories and the edition (OpenSpec change stories-and-editions): how the same news from several
// sources shows, and what the edition looks like, in the quiet reader the maintainer chose. One story per
// alternative, each at a phone and a computer width. Shots: `make proposal-shots NAME=edition`.
const meta: Meta = { title: 'Proposals/edition', parameters: { layout: 'fullscreen' } }
export default meta

type Copy = { source: string; hue: Hue; title: string; time: string }
type Entry = { id: number; lead: Copy; also: Copy[]; excerpt: string; minutes: number; about: string }

const entries: Entry[] = [
  {
    id: 1,
    lead: {
      source: 'Il Post',
      hue: 'orange',
      time: '09:12',
      title: 'L’Unione Europea ha trovato un accordo sulle regole per l’intelligenza artificiale nei servizi pubblici',
    },
    also: [
      {
        source: 'Internazionale',
        hue: 'red',
        time: '10:03',
        title: 'Bruxelles mette limiti all’AI in scuole e ospedali',
      },
      { source: 'Reuters', hue: 'blue', time: '08:51', title: 'EU agrees curbs on AI in public services' },
      {
        source: 'Wired Italia',
        hue: 'violet',
        time: '11:20',
        title: 'Cosa cambia con il nuovo accordo europeo sull’AI',
      },
    ],
    excerpt:
      'Dopo tre giorni di negoziati i governi hanno accettato limiti più stretti per i sistemi usati da scuole, ospedali e tribunali.',
    minutes: 6,
    about: 'Unione Europea',
  },
  {
    id: 2,
    lead: {
      source: 'Internazionale',
      hue: 'red',
      time: 'ieri',
      title: 'Su Marte un rover ha trovato rocce che si formano solo nell’acqua',
    },
    also: [
      { source: 'NASA', hue: 'blue', time: 'ieri', title: 'Perseverance finds water-formed rocks in Jezero' },
      {
        source: 'Quanta Magazine',
        hue: 'violet',
        time: '07:10',
        title: 'Le rocce di Jezero e l’acqua che non c’è più',
      },
    ],
    excerpt:
      'Le analisi del rover indicano argille che si depositano soltanto in laghi rimasti fermi per migliaia di anni.',
    minutes: 5,
    about: 'Marte',
  },
  {
    id: 3,
    lead: {
      source: 'Field Notes',
      hue: 'teal',
      time: '08:40',
      title: 'Perché SQLite basta per la maggior parte delle app',
    },
    also: [{ source: 'The Go Blog', hue: 'cyan', time: 'ieri', title: 'SQLite in Go senza cgo' }],
    excerpt: 'Un solo file, nessun server, transazioni affidabili. Abbiamo riportato tre servizi su SQLite.',
    minutes: 4,
    about: 'SQLite',
  },
  {
    id: 4,
    lead: {
      source: 'Quanta Magazine',
      hue: 'violet',
      time: '07:55',
      title: 'I corvi ricordano i volti per anni, e lo insegnano ai piccoli',
    },
    also: [],
    excerpt: 'Un esperimento durato diciassette anni mostra che la memoria passa da una generazione all’altra.',
    minutes: 7,
    about: 'animali',
  },
  {
    id: 5,
    lead: { source: 'NASA', hue: 'blue', time: '07:20', title: 'La mappa più profonda del fondale oceanico finora' },
    also: [],
    excerpt: 'Un satellite ha misurato la superficie del mare con tanta precisione da vedere le montagne sotto.',
    minutes: 3,
    about: 'oceani',
  },
  {
    id: 6,
    lead: { source: 'The Go Blog', hue: 'cyan', time: 'ieri', title: 'Go 1.26: cosa cambia per i server' },
    also: [],
    excerpt: 'Un garbage collector più rapido e un nuovo modo di misurare dove va il tempo di una richiesta.',
    minutes: 5,
    about: 'Go',
  },
]
const more = 12
const articles = entries.reduce((n, e) => n + 1 + e.also.length, 0)

/** The sources of a story as overlapping dots, each in its source's hue. */
function Dots({ copies }: { copies: Copy[] }) {
  return (
    <span className="flex shrink-0 -space-x-1" aria-hidden>
      {copies.map((c) => (
        <span key={c.source} data-hue={c.hue} className="size-2.5 rounded-full bg-hue-solid ring-2 ring-surface" />
      ))}
    </span>
  )
}

/** "Il Post e altre 3 fonti" */
function Covered({ e }: { e: Entry }) {
  if (e.also.length === 0) return <span className="text-default">{e.lead.source}</span>
  return (
    <span className="inline-flex items-center gap-1.5">
      <Dots copies={[e.lead, ...e.also]} />
      <span>
        <span className="text-default">{e.lead.source}</span>{' '}
        {e.also.length === 1 ? 'e un’altra fonte' : `e altre ${e.also.length} fonti`}
      </span>
    </span>
  )
}

/** The other sources' headlines of a story, under its lead. */
function Others({ e, serif }: { e: Entry; serif?: boolean }) {
  return (
    <ul className="flex flex-col gap-1.5 border-l-2 border-default pl-3">
      {e.also.map((c) => (
        <li key={c.source} className="flex flex-col">
          <span className={`text-strong ${serif ? 'font-serif text-[1rem] leading-[1.35]' : 'text-body'}`}>
            {c.title}
          </span>
          <span className="text-meta text-muted">
            {c.source} · {c.time}
          </span>
        </li>
      ))}
    </ul>
  )
}

function Finish({ center }: { center?: boolean }) {
  return (
    <div className={`flex flex-col gap-3 py-10 ${center ? 'items-center text-center' : ''}`}>
      <p className="font-serif text-[1.25rem] leading-snug text-strong">Fine dell’edizione.</p>
      <p className="text-body text-muted">
        {articles} articoli in {entries.length} notizie. Altri {more} restano in Da leggere.
      </p>
      <Button>
        <Icon name="check" /> Ho finito
      </Button>
    </div>
  )
}

/* A: Nella lista. No new screen: "Edizione" is the first pill of the quiet reader, and a story is one card in the
   list with its sources as dots. Opening it shows the lead article, with the other sources' headlines above the
   text. The list ends with "Ho finito". */
function InTheList() {
  const open = entries[0]
  return (
    <div className="flex min-h-dvh bg-canvas lg:h-dvh">
      <section className="flex w-full flex-col lg:w-[400px] lg:shrink-0 lg:border-r lg:border-default">
        <header className="flex flex-col gap-3 px-4 pt-4 pb-3">
          <div className="flex items-center gap-2">
            <Button variant="ghost" size="sm" className="ui-btn--icon -ml-2" aria-label="Fonti e impostazioni">
              <Icon name="menu" />
            </Button>
            <h1 className="text-h1 text-strong">Edizione</h1>
            <span className="mt-1 text-meta text-muted">da ieri alle 18</span>
          </div>
          <div className="-mx-4 flex gap-1.5 overflow-x-auto px-4">
            {['Edizione', 'Da leggere', 'Tutto', 'Salvati'].map((t, i) => (
              <button
                key={t}
                type="button"
                aria-pressed={i === 0}
                className={`shrink-0 rounded-full px-3 py-1 text-meta ${i === 0 ? 'bg-accent text-on-accent' : 'bg-surface text-default hover:bg-hover'}`}
              >
                {t}
              </button>
            ))}
          </div>
        </header>
        <ul className="flex-1 px-2 lg:overflow-y-auto">
          {entries.map((e) => (
            <li key={e.id}>
              <button
                type="button"
                aria-current={e.id === open.id}
                className={`relative flex w-full flex-col gap-1 rounded-card px-4 py-3 text-left ${e.id === open.id ? 'bg-surface shadow-2' : 'hover:bg-hover'}`}
              >
                <span className="absolute top-[1.15rem] left-1.5 size-1.5 rounded-full bg-accent" />
                <span className="line-clamp-2 text-[0.9375rem] leading-[1.35] font-semibold text-strong">
                  {e.lead.title}
                </span>
                <span className="line-clamp-2 text-meta text-muted">
                  <Covered e={e} /> · {e.lead.time}
                </span>
              </button>
            </li>
          ))}
          <li className="px-4">
            <Finish />
          </li>
        </ul>
      </section>
      <article className="hidden min-w-0 flex-1 flex-col bg-surface lg:flex">
        <div className="flex h-12 items-center justify-end gap-1 px-4">
          <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Riassunto">
            <Icon name="sparkles" />
          </Button>
          <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Salva">
            <Icon name="star" />
          </Button>
          <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Apri l’originale">
            <Icon name="external-link" />
          </Button>
        </div>
        <div className="overflow-y-auto">
          <div className="mx-auto max-w-[38rem] px-8 pt-6 pb-16">
            <p className="text-meta text-muted">
              {open.lead.source} — oggi alle {open.lead.time}
            </p>
            <h2 className="mt-4 font-serif text-[2.375rem] leading-[1.1] tracking-[-0.015em] text-strong">
              {open.lead.title}
            </h2>
            <div className="mt-6 flex flex-col gap-2 rounded-card bg-sunken p-4">
              <p className="text-meta font-medium text-default">Ne parlano anche</p>
              <Others e={open} />
            </div>
            <div className="mt-10 flex flex-col gap-5 font-serif text-[1.25rem] leading-[1.7] text-default">
              {body.slice(0, 2).map((p) => (
                <p key={p}>{p}</p>
              ))}
            </div>
          </div>
        </div>
      </article>
    </div>
  )
}

/* B: Rassegna. The edition is a page of its own, one quiet column like an article: a numbered list of the news, the
   most covered first, each with its sources. A story opens in place to show every source's headline. It ends. */
function Review() {
  return (
    <div className="min-h-dvh bg-surface">
      <div className="mx-auto max-w-[40rem] px-5 pt-4 pb-10 lg:px-8 lg:pt-10">
        <div className="flex items-center gap-1">
          <Button variant="ghost" size="sm" className="ui-btn--icon -ml-2" aria-label="Torna alla lista">
            <Icon name="arrow-left" />
          </Button>
          <Button variant="ghost" size="sm" className="ui-btn--icon ml-auto" aria-label="Chiedi">
            <Icon name="sparkles" />
          </Button>
        </div>
        <header className="mt-4 border-b border-default pb-5">
          <p className="text-meta text-muted">Domenica 20 dicembre · da ieri alle 18</p>
          <h1 className="mt-1 font-serif text-[2.25rem] leading-[1.1] tracking-[-0.015em] text-strong lg:text-[2.75rem]">
            L’edizione
          </h1>
          <p className="mt-2 text-body text-muted">
            {entries.length} notizie da {articles} articoli · 30 minuti
          </p>
        </header>
        <ol className="flex flex-col">
          {entries.map((e, i) => (
            <li key={e.id} className="flex gap-4 border-b border-soft py-5">
              <span className="w-5 shrink-0 pt-1 text-right font-serif text-[1.125rem] text-faint tabular-nums">
                {i + 1}
              </span>
              <div className="flex min-w-0 flex-1 flex-col gap-2">
                <h2
                  className={`font-serif leading-[1.2] text-strong ${i === 0 ? 'text-[1.625rem] lg:text-[1.875rem]' : 'text-[1.25rem]'}`}
                >
                  {e.lead.title}
                </h2>
                {i === 0 && <p className="font-serif text-[1.0625rem] leading-[1.55] text-default">{e.excerpt}</p>}
                <p className="text-meta text-muted">
                  <Covered e={e} /> · {e.minutes} min
                </p>
                {i === 0 && <Others e={e} serif />}
              </div>
            </li>
          ))}
        </ol>
        <Finish center />
      </div>
    </div>
  )
}

/* C: Prima pagina. A front page in the quiet reader's type: the most covered news large with all its sources, the
   next two beside it, the rest in a grid. On a phone it is one column in the same order. It ends. */
function FrontPage() {
  const [lead, second, third, ...rest] = entries
  return (
    <div className="min-h-dvh bg-surface">
      <main className="mx-auto max-w-6xl px-5 pb-6 lg:px-10">
        <div className="flex items-center gap-1 pt-4">
          <Button variant="ghost" size="sm" className="ui-btn--icon -ml-2" aria-label="Fonti e impostazioni">
            <Icon name="menu" />
          </Button>
          <Button variant="ghost" size="sm" className="ui-btn--icon ml-auto" aria-label="Chiedi">
            <Icon name="sparkles" />
          </Button>
        </div>
        <header className="flex flex-wrap items-baseline justify-between gap-2 border-b-2 border-strong pt-2 pb-4">
          <h1 className="font-serif text-[2.25rem] leading-none tracking-[-0.02em] text-strong lg:text-[3rem]">
            L’edizione
          </h1>
          <p className="text-meta text-muted">Domenica 20 dicembre · da ieri alle 18 · {articles} articoli</p>
        </header>
        <div className="grid gap-8 border-b border-default py-8 lg:grid-cols-[2fr_1fr]">
          <article className="flex flex-col gap-3">
            <p className="text-meta font-medium text-accent">
              {lead.about} · {1 + lead.also.length} fonti
            </p>
            <h2 className="font-serif text-[1.875rem] leading-[1.12] tracking-[-0.015em] text-strong lg:text-[2.75rem]">
              {lead.lead.title}
            </h2>
            <p className="font-serif text-[1.125rem] leading-[1.6] text-default">{lead.excerpt}</p>
            <p className="text-meta text-muted">
              {lead.lead.source} · {lead.lead.time} · {lead.minutes} min
            </p>
            <div className="mt-2">
              <Others e={lead} serif />
            </div>
          </article>
          <div className="flex flex-col lg:border-l lg:border-default lg:pl-8">
            {[second, third].map((e) => (
              <article key={e.id} className="flex flex-col gap-1.5 border-b border-soft py-4 first:pt-0 last:border-0">
                <h3 className="font-serif text-[1.375rem] leading-[1.25] text-strong">{e.lead.title}</h3>
                <p className="line-clamp-3 font-serif text-[1rem] leading-[1.5] text-default">{e.excerpt}</p>
                <p className="text-meta text-muted">
                  <Covered e={e} />
                </p>
              </article>
            ))}
          </div>
        </div>
        <div className="grid gap-x-8 lg:grid-cols-3">
          {rest.map((e) => (
            <article key={e.id} className="flex flex-col gap-1.5 border-b border-soft py-5">
              <p className="text-meta text-muted">{e.lead.source}</p>
              <h3 className="font-serif text-[1.1875rem] leading-[1.3] text-strong">{e.lead.title}</h3>
              <p className="line-clamp-2 text-meta text-muted">{e.excerpt}</p>
            </article>
          ))}
        </div>
        <Finish center />
      </main>
    </div>
  )
}

export const A_Nella_lista: StoryObj = { name: 'A · Nella lista', render: () => <InTheList /> }
export const B_Rassegna: StoryObj = { name: 'B · Rassegna', render: () => <Review /> }
export const C_Prima_pagina: StoryObj = { name: 'C · Prima pagina', render: () => <FrontPage /> }
