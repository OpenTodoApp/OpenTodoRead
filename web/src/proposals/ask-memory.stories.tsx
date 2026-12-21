import type { Meta, StoryObj } from '@storybook/react-vite'
import type { ReactNode } from 'react'
import { Button, Icon, Kbd, type Hue, type IconName } from '../ui'

// Proposals for using the memory: ask «what do I know about X?» and Read answers from what the person kept, their
// highlights and their notes, citing each. Without an AI it works by search and links: it gathers the person's own
// words first, then what they highlighted, the articles, where they placed them, what links to them, and what is new
// about it. With an AI it also writes a short answer on top, each sentence cited. One story per way to show the
// answer, plus «Lo sai già» in the article (the memory speaks up while reading) and asking from anywhere (⌘K). At a
// phone and a computer width. Shots: `make proposal-shots NAME=ask-memory`.
const meta: Meta = { title: 'Proposals/ask-memory', parameters: { layout: 'fullscreen' } }
export default meta

type Quote = { n: number; text: string; note?: string; title: string; source: string; hue: Hue; when: string }

const quotes: Quote[] = [
  {
    n: 1,
    text: 'Un solo file, nessun server, transazioni affidabili: la complessità che togli è quella che non devi più sorvegliare.',
    note: 'Da citare nel post su OpenTodo Read.',
    title: 'Perché SQLite basta per la maggior parte delle app',
    source: 'Field Notes',
    hue: 'teal',
    when: 'marzo 2025',
  },
  {
    n: 2,
    text: 'Il collo di bottiglia non è mai stato il database, ma la rete tra noi e il database.',
    title: 'Perché SQLite basta per la maggior parte delle app',
    source: 'Field Notes',
    hue: 'teal',
    when: 'marzo 2025',
  },
  {
    n: 3,
    text: 'Con WAL i lettori non bloccano più chi scrive: per un’app con un solo server è quasi sempre abbastanza.',
    note: 'Attivato in Read: busy_timeout 5s.',
    title: 'SQLite in produzione, tre anni dopo',
    source: 'Ben Johnson',
    hue: 'blue',
    when: 'novembre 2025',
  },
  {
    n: 4,
    text: 'Litestream copia ogni pagina scritta su un bucket: il backup smette di essere un evento.',
    title: 'Backup continui per SQLite',
    source: 'Fly Blog',
    hue: 'violet',
    when: 'giugno 2026',
  },
]

const kept = [
  {
    title: 'Perché SQLite basta per la maggior parte delle app',
    source: 'Field Notes',
    hue: 'teal' as Hue,
    when: 'mar 2025',
    marks: 2,
  },
  {
    title: 'SQLite in produzione, tre anni dopo',
    source: 'Ben Johnson',
    hue: 'blue' as Hue,
    when: 'nov 2025',
    marks: 1,
  },
  { title: 'Backup continui per SQLite', source: 'Fly Blog', hue: 'violet' as Hue, when: 'giu 2026', marks: 1 },
  {
    title: 'Postgres o SQLite? Dipende da quante macchine hai',
    source: 'Changelog',
    hue: 'orange' as Hue,
    when: 'ott 2026',
    marks: 0,
  },
]

const related = ['Postgres', 'Litestream', 'Backup', 'Go']
const fresh = [
  { title: 'SQLite 3.52 porta le colonne generate negli indici', source: 'SQLite News', hue: 'teal' as Hue },
  { title: 'Turso apre il suo fork di SQLite ai contributi', source: 'Hacker News', hue: 'orange' as Hue },
]

function Dot({ hue }: { hue: Hue }) {
  return <span aria-hidden="true" data-hue={hue} className="size-2 shrink-0 rounded-full bg-hue-solid" />
}

function Cite({ n }: { n: number }) {
  return (
    <sup className="mx-0.5 rounded-chip bg-accent-soft px-1 text-[0.6875rem] font-semibold text-accent not-italic">
      {n}
    </sup>
  )
}

/** The question, as a large field: the same in every proposal. */
function Ask({ value = 'Cosa so di SQLite?', big }: { value?: string; big?: boolean }) {
  return (
    <label
      className={`flex items-center gap-3 rounded-card border border-default bg-surface px-4 shadow-1 ${big ? 'py-4' : 'py-2.5'}`}
    >
      <Icon name="library" className="text-accent" />
      <input
        aria-label="Chiedi alla memoria"
        defaultValue={value}
        className={`min-w-0 flex-1 bg-transparent text-strong outline-none ${big ? 'font-serif text-[1.5rem]' : 'text-body'}`}
      />
      <Kbd>↵</Kbd>
    </label>
  )
}

/** The answer of the AI, each sentence cited; without an AI, the plain line that counts what was found. */
function Answer() {
  return (
    <div className="flex flex-col gap-3">
      <p className="font-serif text-[1.1875rem] leading-[1.7] text-strong">
        Per te SQLite è la scelta giusta quando c’è una macchina sola: hai sottolineato che toglie complessità da
        sorvegliare
        <Cite n={1} /> e che il vero limite è la rete, non il database
        <Cite n={2} />. Con WAL hai risolto i lettori che bloccavano chi scrive, e l’hai attivato in Read
        <Cite n={3} />. Ti manca ancora un backup continuo: l’articolo su Litestream è l’unico che ne parla
        <Cite n={4} />.
      </p>
      <p className="flex items-center gap-2 text-meta text-muted">
        <Icon name="sparkles" size="xs" />
        Scritto dall’AI solo con quello che hai conservato. Senza AI vedi tutto il resto qui sotto, uguale.
      </p>
    </div>
  )
}

/** Without an AI, the first line counts what the memory holds about it. */
function Counted() {
  return (
    <p className="text-body text-default">
      Di <b>SQLite</b> hai conservato <b>4 articoli</b> in un anno e mezzo, con <b>4 sottolineature</b> e <b>2 note</b>;
      quasi tutto in <b>Tecnologia › Database</b>.
    </p>
  )
}

function QuoteCard({ q, compact }: { q: Quote; compact?: boolean }) {
  return (
    <figure className="flex flex-col gap-2 rounded-card border border-soft bg-surface p-4">
      <span className="flex items-center gap-2 text-meta text-muted">
        <Cite n={q.n} />
        <Dot hue={q.hue} />
        {q.source} · {q.when}
      </span>
      <blockquote className="border-l-2 border-accent pl-3 font-serif text-[1.0625rem] leading-[1.6] text-strong">
        {q.text}
      </blockquote>
      {q.note && (
        <figcaption className="flex items-start gap-1.5 text-meta text-default">
          <Icon name="pencil" size="xs" className="mt-0.5" />
          {q.note}
        </figcaption>
      )}
      {!compact && <span className="truncate text-meta text-muted">{q.title}</span>}
    </figure>
  )
}

function Section({ title, icon, children }: { title: string; icon: IconName; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-3">
      <h2 className="flex items-center gap-2 text-meta font-medium tracking-wide text-muted uppercase">
        <Icon name={icon} size="xs" />
        {title}
      </h2>
      {children}
    </section>
  )
}

function Timeline() {
  const months = [
    '2025',
    '',
    '',
    '',
    '',
    '',
    '',
    '',
    '',
    '',
    '',
    '',
    '2026',
    '',
    '',
    '',
    '',
    '',
    '',
    '',
    '',
    '',
    '',
    '',
  ]
  const hits = new Set([2, 10, 17, 21])
  return (
    <div role="img" aria-label="Quando hai conservato articoli su SQLite: marzo e novembre 2025, giugno e ottobre 2026">
      <div className="flex items-end gap-1">
        {months.map((_, i) => (
          <span key={i} className={`w-full rounded-sm ${hits.has(i) ? 'h-6 bg-accent' : 'h-1.5 bg-sunken'}`} />
        ))}
      </div>
      <div className="mt-1 flex justify-between text-hint text-faint">
        <span>gen 2025</span>
        <span>gen 2026</span>
        <span>oggi</span>
      </div>
    </div>
  )
}

function KeptList() {
  return (
    <ul className="flex flex-col divide-y divide-soft rounded-card border border-soft bg-surface px-4">
      {kept.map((k) => (
        <li key={k.title} className="flex items-center gap-3 py-2.5">
          <Dot hue={k.hue} />
          <span className="min-w-0 flex-1 truncate text-body text-strong">{k.title}</span>
          {k.marks > 0 && (
            <span className="flex items-center gap-1 text-meta text-muted">
              <Icon name="highlighter" size="xs" />
              {k.marks}
            </span>
          )}
          <span className="text-meta text-faint">{k.when}</span>
        </li>
      ))}
    </ul>
  )
}

function Links() {
  return (
    <div className="flex flex-wrap gap-2">
      {related.map((r) => (
        <a key={r} href="#" className="rounded-full border border-default bg-surface px-3 py-1 text-meta text-default">
          {r}
        </a>
      ))}
    </div>
  )
}

function Fresh() {
  return (
    <ul className="flex flex-col gap-2">
      {fresh.map((f) => (
        <li key={f.title} className="flex items-center gap-2 text-meta text-default">
          <Dot hue={f.hue} />
          <span className="min-w-0 flex-1 truncate">{f.title}</span>
          <span className="text-faint">{f.source}</span>
        </li>
      ))}
    </ul>
  )
}

function Head({ children }: { children?: ReactNode }) {
  return (
    <p className="flex items-center gap-2 text-meta text-muted">
      <Button variant="ghost" size="sm" className="ui-btn--icon -ml-2 lg:hidden" aria-label="Menu">
        <Icon name="menu" />
      </Button>
      Memoria
      {children}
    </p>
  )
}

/* A: Il dossier (recommended). The answer is a page about the subject, as a well-kept file: the question large on
   top; the AI's short answer with numbered citations (without an AI, one line that counts what you kept); a strip of
   when you kept things about it; then your notes and highlights first, because they are yours; the articles; what
   it links to; and what is new about it now. On a computer the evidence sits in two columns. */
function Dossier() {
  return (
    <div className="min-h-dvh bg-canvas">
      <div className="mx-auto flex max-w-[64rem] flex-col gap-8 px-4 pt-4 pb-16 lg:px-8 lg:pt-10">
        <Head />
        <Ask big />
        <div className="flex flex-col gap-4">
          <Answer />
          <Counted />
          <Timeline />
        </div>
        <div className="grid gap-8 lg:grid-cols-[minmax(0,1fr)_20rem]">
          <Section title="Le tue parole" icon="highlighter">
            <div className="grid gap-3 sm:grid-cols-2">
              {quotes.map((q) => (
                <QuoteCard key={q.n} q={q} />
              ))}
            </div>
          </Section>
          <div className="flex flex-col gap-8">
            <Section title="Conservati · 4" icon="library">
              <KeptList />
            </Section>
            <Section title="Si collega a" icon="layers">
              <Links />
            </Section>
            <Section title="Di nuovo se ne parla" icon="newspaper">
              <Fresh />
            </Section>
          </div>
        </div>
      </div>
    </div>
  )
}

/* B: Conversazione. Asking is a conversation in the memory: the question as a bubble, the answer beside it with its
   citations as chips you open in place, and two follow-ups to ask next ("E Postgres?", "Cosa mi manca?"). Without an
   AI the answer is the found quotes, one after the other, with the same follow-ups. Light, quick, but the evidence is
   folded. */
function Conversation() {
  return (
    <div className="flex min-h-dvh flex-col bg-canvas">
      <div className="mx-auto flex w-full max-w-[44rem] flex-1 flex-col gap-6 px-4 pt-4 pb-6 lg:pt-10">
        <Head />
        <div className="self-end rounded-card rounded-br-sm bg-accent px-4 py-2 text-body text-on-accent">
          Cosa so di SQLite?
        </div>
        <div className="flex flex-col gap-4 rounded-card rounded-bl-sm border border-soft bg-surface p-4">
          <Answer />
          <div className="flex flex-wrap gap-2">
            {quotes.map((q) => (
              <span
                key={q.n}
                className="flex items-center gap-1.5 rounded-full bg-sunken px-2.5 py-1 text-meta text-default"
              >
                <Cite n={q.n} />
                {q.source}
              </span>
            ))}
          </div>
          <QuoteCard q={quotes[2]} compact />
        </div>
        <div className="flex flex-wrap gap-2">
          {['E Postgres?', 'Cosa mi manca?', 'Cosa ho scritto io?'].map((f) => (
            <button
              key={f}
              type="button"
              className="rounded-full border border-default bg-surface px-3 py-1.5 text-meta text-default"
            >
              {f}
            </button>
          ))}
        </div>
        <div className="mt-auto">
          <Ask value="" />
        </div>
      </div>
    </div>
  )
}

/* C: Costellazione. The subject in the middle and what you kept around it, closer when it is more about it, larger
   when you marked it more, coloured by its category; lines join what links. Selecting a dot opens its quotes on the
   side. The AI's answer sits above the map. The most experimental: it shows the shape of what you know, and where it
   is thin. */
function Constellation() {
  const dots: [number, number, number, Hue, string][] = [
    [30, 35, 22, 'teal', 'Perché SQLite basta'],
    [70, 30, 16, 'blue', 'SQLite in produzione'],
    [72, 70, 14, 'violet', 'Backup continui'],
    [26, 72, 10, 'orange', 'Postgres o SQLite?'],
    [88, 50, 8, 'blue', 'Go e database/sql'],
    [12, 52, 7, 'orange', 'Turso'],
  ]
  return (
    <div className="min-h-dvh bg-canvas">
      <div className="mx-auto flex max-w-[72rem] flex-col gap-6 px-4 pt-4 pb-16 lg:px-8 lg:pt-10">
        <Head />
        <Ask />
        <Answer />
        <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_22rem]">
          <svg
            viewBox="0 0 100 100"
            role="img"
            aria-label="Quello che sai di SQLite, come una mappa"
            className="aspect-square w-full max-w-[40rem] rounded-card border border-soft bg-surface"
          >
            {dots.map(([x, y], i) => (
              <line key={i} x1="50" y1="50" x2={x} y2={y} className="stroke-[var(--ot-border)]" strokeWidth="0.4" />
            ))}
            <line
              x1="30"
              y1="35"
              x2="70"
              y2="30"
              className="stroke-[var(--ot-border)]"
              strokeWidth="0.3"
              strokeDasharray="1 1"
            />
            <circle cx="50" cy="50" r="9" className="fill-[var(--ot-accent)]" />
            <text x="50" y="51.5" textAnchor="middle" className="fill-[var(--ot-on-accent)] text-[3.2px] font-semibold">
              SQLite
            </text>
            {dots.map(([x, y, r, hue, t]) => (
              <g key={t} data-hue={hue}>
                <circle cx={x} cy={y} r={r / 4} className="fill-hue-solid opacity-80" />
                <text x={x} y={y + r / 4 + 3.5} textAnchor="middle" className="fill-[var(--ot-muted)] text-[2.6px]">
                  {t}
                </text>
              </g>
            ))}
          </svg>
          <div className="flex flex-col gap-3">
            <QuoteCard q={quotes[0]} />
            <QuoteCard q={quotes[1]} />
          </div>
        </div>
      </div>
    </div>
  )
}

/* Lo sai già: in an article, the memory speaks up when you kept something close to it, with your own highlight and
   note, so what you read meets what you already know. The same for every proposal. */
function InArticle() {
  return (
    <div className="min-h-dvh bg-canvas">
      <article className="mx-auto flex max-w-[40rem] flex-col gap-4 px-4 pt-6 lg:pt-12">
        <p className="text-meta text-muted">SQLite News · 6 min</p>
        <h1 className="font-serif text-[2rem] leading-[1.15] text-strong">
          SQLite 3.52 porta le colonne generate negli indici
        </h1>
        <aside className="flex flex-col gap-3 rounded-card border border-accent/40 bg-accent-soft p-4">
          <p className="flex items-center gap-2 text-meta font-medium text-accent">
            <Icon name="library" size="xs" />
            Lo sai già: ne hai conservati 4, l’ultimo a ottobre
          </p>
          <blockquote className="border-l-2 border-accent pl-3 font-serif text-body text-strong">
            {quotes[2].text}
          </blockquote>
          <p className="flex items-center gap-1.5 text-meta text-default">
            <Icon name="pencil" size="xs" />
            {quotes[2].note}
          </p>
          <a href="#" className="text-meta text-accent">
            Cosa so di SQLite →
          </a>
        </aside>
        <p className="font-serif text-[1.1875rem] leading-[1.7] text-default">
          Una novità piccola che cambia come si scrivono le query più comuni: ora un indice può coprire una colonna
          calcolata, e le ricerche per anno o per dominio non leggono più tutta la tabella.
        </p>
      </article>
    </div>
  )
}

/* Da ovunque: ⌘K (or the search in the sidebar) asks the memory as well as searching: the first lines are what you
   know, then the articles. The same for every proposal. */
function Anywhere() {
  return (
    <div className="min-h-dvh bg-canvas/80 px-4 pt-16 lg:pt-24">
      <div className="mx-auto flex max-w-[40rem] flex-col gap-2 rounded-card border border-default bg-surface p-3 shadow-2">
        <Ask value="sqlite backup" />
        <p className="px-2 pt-2 text-meta font-medium tracking-wide text-muted uppercase">Dalla tua memoria</p>
        <button type="button" className="flex items-center gap-3 rounded-control bg-hover px-3 py-2 text-left">
          <Icon name="library" className="text-accent" />
          <span className="flex min-w-0 flex-col">
            <span className="text-body text-strong">Cosa so di «sqlite backup»</span>
            <span className="truncate text-meta text-muted">
              1 sottolineatura, 2 articoli conservati · Tecnologia › Database
            </span>
          </span>
        </button>
        <p className="px-2 pt-2 text-meta font-medium tracking-wide text-muted uppercase">Articoli</p>
        {fresh.map((f) => (
          <span key={f.title} className="flex items-center gap-3 px-3 py-2 text-body text-default">
            <Dot hue={f.hue} />
            <span className="truncate">{f.title}</span>
          </span>
        ))}
      </div>
    </div>
  )
}

export const A_Il_dossier: StoryObj = { name: 'A · Il dossier', render: () => <Dossier /> }
export const B_Conversazione: StoryObj = { name: 'B · Conversazione', render: () => <Conversation /> }
export const C_Costellazione: StoryObj = { name: 'C · Costellazione', render: () => <Constellation /> }
export const Lo_sai_gia: StoryObj = { name: 'Lo sai già', render: () => <InArticle /> }
export const Da_ovunque: StoryObj = { name: 'Da ovunque', render: () => <Anywhere /> }
