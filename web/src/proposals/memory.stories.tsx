import type { Meta, StoryObj } from '@storybook/react-vite'
import { Button, Chip, Icon, Kbd, type Hue } from '../ui'

// Proposals for the memory: what a person keeps ("Conserva") stays for good, with its full text, their highlights and
// notes, sorted into categories by their rules (and by the AI when a key is set), and found again by searching,
// browsing, or through MCP. One story per way to look at the memory, plus how highlighting works in the article, which
// is the same for all three. Each at a phone and a computer width; the app's sidebar gains "Memoria" and is left out.
// Shots: `make proposal-shots NAME=memory`.
const meta: Meta = { title: 'Proposals/memory', parameters: { layout: 'fullscreen' } }
export default meta

type Mark = { text: string; note?: string }
type Kept = {
  id: number
  title: string
  source: string
  hue: Hue
  kept: string
  path: string[]
  minutes: number
  marks: Mark[]
  note?: string
  by?: 'rule' | 'ai'
}

const kept: Kept[] = [
  {
    id: 1,
    title: 'Perché SQLite basta per la maggior parte delle app',
    source: 'Field Notes',
    hue: 'teal',
    kept: 'oggi',
    path: ['Tecnologia', 'Database'],
    minutes: 6,
    by: 'rule',
    marks: [
      {
        text: 'Un solo file, nessun server, transazioni affidabili: la complessità che togli è quella che non devi più sorvegliare.',
        note: 'Da citare nel post su OpenTodo Read.',
      },
      { text: 'Il collo di bottiglia non è mai stato il database, ma la rete tra noi e il database.' },
    ],
  },
  {
    id: 2,
    title: 'I corvi ricordano i volti per anni, e lo insegnano ai piccoli',
    source: 'Quanta Magazine',
    hue: 'violet',
    kept: 'ieri',
    path: ['Scienza', 'Animali'],
    minutes: 9,
    by: 'ai',
    marks: [{ text: 'Gli uccelli che non avevano mai visto la maschera la sgridavano comunque: l’avevano imparato.' }],
    note: 'Memoria culturale negli animali: cercare altri studi.',
  },
  {
    id: 3,
    title: 'L’Unione Europea ha trovato un accordo sulle regole per l’intelligenza artificiale nei servizi pubblici',
    source: 'Il Post',
    hue: 'orange',
    kept: '18 dic',
    path: ['Europa'],
    minutes: 5,
    by: 'ai',
    marks: [
      { text: 'Le regole valgono dal 2028 per scuole, ospedali e tribunali.', note: 'Data da ricordare.' },
      { text: 'Chi le viola rischia multe fino al 6% del fatturato.' },
      { text: 'Ogni sistema dovrà spiegare le sue decisioni a chi le subisce.' },
    ],
  },
  {
    id: 4,
    title: 'Go 1.26: cosa cambia per i server',
    source: 'The Go Blog',
    hue: 'cyan',
    kept: '15 dic',
    path: ['Tecnologia', 'Go'],
    minutes: 7,
    by: 'rule',
    marks: [],
  },
  {
    id: 5,
    title: 'Su Marte un rover ha trovato rocce che si formano solo nell’acqua',
    source: 'Internazionale',
    hue: 'red',
    kept: '12 dic',
    path: ['Scienza', 'Spazio'],
    minutes: 5,
    marks: [{ text: 'Le immagini del cratere Jezero confermano che per milioni di anni lì c’era un lago.' }],
  },
]

/** The categories: the person's own, then those the AI added (marked), with what they hold. */
const tree: { name: string; n: number; ai?: boolean; children?: { name: string; n: number; ai?: boolean }[] }[] = [
  {
    name: 'Tecnologia',
    n: 48,
    children: [
      { name: 'Database', n: 21 },
      { name: 'Go', n: 17 },
      { name: 'Sicurezza', n: 10, ai: true },
    ],
  },
  {
    name: 'Scienza',
    n: 31,
    children: [
      { name: 'Animali', n: 9, ai: true },
      { name: 'Spazio', n: 22 },
    ],
  },
  { name: 'Europa', n: 26, ai: true },
  { name: 'Da citare', n: 12 },
]
const total = 117

function Dot({ hue }: { hue: Hue }) {
  return <span aria-hidden="true" data-hue={hue} className="size-2 shrink-0 rounded-full bg-hue-solid" />
}

function Search({ wide }: { wide?: boolean }) {
  return (
    <label
      className={`flex items-center gap-2 rounded-control bg-sunken px-3 py-2 text-body text-muted ${wide ? 'lg:max-w-[36rem]' : ''}`}
    >
      <Icon name="search" size="sm" />
      <span className="flex-1">Cerca nel testo, nelle sottolineature e nelle note</span>
      <Kbd>/</Kbd>
    </label>
  )
}

function Header({ title, children }: { title: string; children?: React.ReactNode }) {
  return (
    <header className="flex flex-col gap-3 px-4 pt-4 pb-3 lg:px-8 lg:pt-8">
      <div className="flex items-center gap-2">
        <Button variant="ghost" size="sm" className="ui-btn--icon -ml-2 lg:hidden" aria-label="Menu">
          <Icon name="menu" />
        </Button>
        <h1 className="text-h1 text-strong">{title}</h1>
        <span className="mt-1 text-meta text-muted tabular-nums">{total}</span>
      </div>
      {children}
    </header>
  )
}

function Path({ k }: { k: Kept }) {
  return (
    <span className="flex items-center gap-1 text-meta text-muted">
      <Icon name="folder" size="xs" />
      {k.path.join(' › ')}
      {k.by === 'ai' && (
        <span data-tip="Messo qui dall’AI" className="text-faint">
          <Icon name="sparkles" size="xs" />
        </span>
      )}
    </span>
  )
}

function Quote({ m, large }: { m: Mark; large?: boolean }) {
  return (
    <figure className="flex flex-col gap-1.5">
      <blockquote
        className={`border-l-2 border-accent pl-3 font-serif text-default ${large ? 'text-[1.1875rem] leading-[1.5]' : 'text-[0.9375rem] leading-[1.5]'}`}
      >
        {m.text}
      </blockquote>
      {m.note && (
        <figcaption className="flex items-start gap-1.5 pl-3 text-meta text-muted">
          <Icon name="pencil" size="xs" />
          {m.note}
        </figcaption>
      )}
    </figure>
  )
}

function Counts({ k }: { k: Kept }) {
  const notes = k.marks.filter((m) => m.note).length + (k.note ? 1 : 0)
  return (
    <span className="flex items-center gap-3 text-meta text-faint tabular-nums">
      {k.marks.length > 0 && (
        <span className="flex items-center gap-1">
          <Icon name="highlighter" size="xs" />
          {k.marks.length}
        </span>
      )}
      {notes > 0 && (
        <span className="flex items-center gap-1">
          <Icon name="pencil" size="xs" />
          {notes}
        </span>
      )}
    </span>
  )
}

/* A: Biblioteca. The memory as a library: the categories as a tree beside the list on a computer (a row of pills on
   a phone), each kept article as a row with its place, its first highlight and how many highlights and notes it has.
   Opening one shows the kept text with the highlights in it. */
function Library() {
  return (
    <div className="flex min-h-dvh bg-canvas lg:h-dvh">
      <nav
        aria-label="Categorie"
        className="hidden w-56 shrink-0 flex-col gap-0.5 border-r border-default px-3 pt-8 lg:flex"
      >
        <span className="flex items-center justify-between rounded-control bg-hover px-2 py-1.5 text-body text-strong">
          Tutta la memoria <span className="text-meta text-muted tabular-nums">{total}</span>
        </span>
        {tree.map((c) => (
          <div key={c.name} className="flex flex-col gap-0.5">
            <span className="flex items-center justify-between px-2 py-1.5 text-body text-default">
              <span className="flex items-center gap-1.5">
                <Icon name="folder" size="sm" />
                {c.name}
                {c.ai && <Icon name="sparkles" size="xs" />}
              </span>
              <span className="text-meta text-muted tabular-nums">{c.n}</span>
            </span>
            {c.children?.map((x) => (
              <span key={x.name} className="flex items-center justify-between py-1 pr-2 pl-8 text-body text-default">
                <span className="flex items-center gap-1.5">
                  {x.name}
                  {x.ai && <Icon name="sparkles" size="xs" />}
                </span>
                <span className="text-meta text-muted tabular-nums">{x.n}</span>
              </span>
            ))}
          </div>
        ))}
        <span className="mt-2 flex items-center gap-1.5 px-2 py-1.5 text-meta text-muted">
          <Icon name="plus" size="xs" /> Nuova categoria
        </span>
      </nav>
      <section tabIndex={0} aria-label="Memoria" className="flex min-w-0 flex-1 flex-col lg:overflow-y-auto">
        <Header title="Memoria">
          <Search wide />
          <div className="flex gap-2 overflow-x-auto lg:hidden">
            {['Tutta', ...tree.map((c) => c.name)].map((n, i) => (
              <span
                key={n}
                className={`shrink-0 rounded-full px-3 py-1 text-meta ${i === 0 ? 'bg-accent text-on-accent' : 'bg-surface text-default'}`}
              >
                {n}
              </span>
            ))}
          </div>
        </Header>
        <ul className="flex max-w-[48rem] flex-col gap-1 px-2 pb-10 lg:px-6">
          {kept.map((k) => (
            <li key={k.id} className="flex flex-col gap-2 rounded-card px-4 py-3 hover:bg-hover">
              <span className="flex min-w-0 items-center gap-2 text-meta text-muted">
                <Dot hue={k.hue} />
                <span className="truncate text-default">{k.source}</span>
                <span aria-hidden="true">·</span>
                <span className="shrink-0">conservato {k.kept}</span>
              </span>
              <span className="line-clamp-2 text-[0.9375rem] leading-[1.35] font-semibold text-strong">{k.title}</span>
              {k.marks[0] && <Quote m={k.marks[0]} />}
              <span className="flex flex-wrap items-center justify-between gap-2">
                <Path k={k} />
                <Counts k={k} />
              </span>
            </li>
          ))}
        </ul>
      </section>
    </div>
  )
}

/* B: Quaderno. The memory as a notebook of what struck you: the highlights and notes come first, large, each with the
   article it is from; articles kept without highlights are one line. Categories are pills above. For citing and
   learning, it reads like a commonplace book; opening a highlight shows it in its article. */
function Notebook() {
  return (
    <div className="min-h-dvh bg-canvas">
      <div className="mx-auto max-w-[44rem]">
        <Header title="Memoria">
          <Search />
          <div className="flex gap-2 overflow-x-auto">
            {['Tutto', 'Sottolineature', 'Note', ...tree.map((c) => c.name)].map((n, i) => (
              <span
                key={n}
                className={`shrink-0 rounded-full px-3 py-1 text-meta ${i === 0 ? 'bg-accent text-on-accent' : 'bg-surface text-default'}`}
              >
                {n}
              </span>
            ))}
          </div>
        </Header>
        <div className="flex flex-col gap-8 px-4 pb-12 lg:px-8">
          {kept.map((k) =>
            k.marks.length === 0 && !k.note ? (
              <p key={k.id} className="flex items-center gap-2 text-meta text-muted">
                <Icon name="bookmark" size="xs" />
                <span className="truncate text-default">{k.title}</span>
                <span className="shrink-0">· {k.source}</span>
              </p>
            ) : (
              <article key={k.id} className="flex flex-col gap-4">
                <header className="flex flex-col gap-1">
                  <span className="flex items-center gap-2 text-meta text-muted">
                    <Dot hue={k.hue} />
                    <span className="text-default">{k.source}</span>
                    <span aria-hidden="true">·</span>
                    <span>{k.kept}</span>
                  </span>
                  <h2 className="text-body font-semibold text-strong">{k.title}</h2>
                  <Path k={k} />
                </header>
                {k.note && (
                  <p className="flex items-start gap-2 rounded-card bg-sunken p-3 text-body text-default">
                    <Icon name="notebook-pen" size="sm" />
                    {k.note}
                  </p>
                )}
                {k.marks.map((m) => (
                  <Quote key={m.text} m={m} large />
                ))}
              </article>
            ),
          )}
        </div>
      </div>
    </div>
  )
}

/* C: Schedario. The memory as drawers: one card per category with how much it holds and its latest pieces, the AI's
   suggested categories marked; search across everything on top, and what was kept lately under it. Good for
   browsing by topic; the list of a drawer is the same as A's. */
function Drawers() {
  const latest = (name: string) => kept.filter((k) => k.path[0] === name).slice(0, 3)
  return (
    <div className="min-h-dvh bg-canvas">
      <div className="mx-auto max-w-[64rem]">
        <Header title="Memoria">
          <Search wide />
        </Header>
        <section className="px-4 pb-4 lg:px-8">
          <h2 className="pb-2 text-meta font-medium text-muted">Conservati di recente</h2>
          <ul className="flex gap-2 overflow-x-auto pb-1">
            {kept.slice(0, 4).map((k) => (
              <li
                key={k.id}
                className="flex w-56 shrink-0 flex-col gap-1.5 rounded-card border border-soft bg-surface p-3"
              >
                <span className="flex items-center gap-2 text-meta text-muted">
                  <Dot hue={k.hue} />
                  <span className="truncate">{k.source}</span>
                </span>
                <span className="line-clamp-2 text-meta font-semibold text-strong">{k.title}</span>
                <Counts k={k} />
              </li>
            ))}
          </ul>
        </section>
        <section className="grid grid-cols-1 gap-3 px-4 pb-12 sm:grid-cols-2 lg:grid-cols-3 lg:px-8">
          {tree.map((c) => (
            <article key={c.name} className="flex flex-col gap-3 rounded-card border border-soft bg-surface p-4">
              <header className="flex items-center justify-between">
                <h2 className="flex items-center gap-1.5 text-body font-semibold text-strong">
                  <Icon name="folder" size="sm" />
                  {c.name}
                  {c.ai && <Icon name="sparkles" size="xs" />}
                </h2>
                <span className="text-meta text-muted tabular-nums">{c.n}</span>
              </header>
              {c.children && (
                <div className="flex flex-wrap gap-1.5">
                  {c.children.map((x) => (
                    <Chip key={x.name}>
                      {x.name} {x.n}
                    </Chip>
                  ))}
                </div>
              )}
              <ul className="flex flex-col gap-1.5">
                {latest(c.name).map((k) => (
                  <li key={k.id} className="truncate text-meta text-default">
                    {k.title}
                  </li>
                ))}
              </ul>
            </article>
          ))}
          <article className="flex flex-col items-start justify-center gap-2 rounded-card border border-dashed border-default p-4 text-meta text-muted">
            <span className="flex items-center gap-1.5 text-body text-default">
              <Icon name="sparkles" size="sm" /> 14 da sistemare
            </span>
            Conservati che nessuna regola ha messo in una categoria. L’AI propone dove, tu confermi.
          </article>
        </section>
      </div>
    </div>
  )
}

/* The same in all three: in the article, "Conserva" keeps it for good (its full text, fetched from the page when the
   feed has only the start) and asks where, suggesting a category. Selecting text shows a small bar: highlight, note,
   copy as a quote with its source. Highlights are marks in the text; notes sit in the margin on a computer and under
   the paragraph on a phone. */
function InTheArticle() {
  return (
    <div className="relative min-h-dvh bg-surface">
      <div className="flex items-center gap-1 px-4 pt-4 lg:px-10">
        <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Indietro">
          <Icon name="arrow-left" />
        </Button>
        <span className="flex-1" />
        <Button variant="primary" size="sm">
          <Icon name="bookmark" size="sm" /> Conservato
        </Button>
        <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Apri l’originale">
          <Icon name="external-link" />
        </Button>
      </div>
      <div className="mx-auto grid max-w-[60rem] gap-x-10 px-5 pt-6 pb-16 lg:grid-cols-[minmax(0,38rem)_14rem] lg:px-10">
        <header className="flex flex-col gap-2 pb-6 lg:col-span-2">
          <span className="flex items-center gap-2 text-meta text-muted">
            <Dot hue="teal" /> <span className="text-default">Field Notes</span> · 6 min ·{' '}
            <span className="flex items-center gap-1">
              <Icon name="folder" size="xs" /> Tecnologia › Database
            </span>
          </span>
          <h1 className="font-serif text-[1.75rem] leading-[1.15] text-strong lg:text-[2.25rem]">
            Perché SQLite basta per la maggior parte delle app
          </h1>
        </header>
        <div className="flex flex-col gap-5 font-serif text-[1.125rem] leading-[1.65] text-default">
          <p>
            Abbiamo riportato tre servizi su SQLite e il pager ha smesso di suonare di notte.{' '}
            <mark className="rounded-[2px] bg-highlight px-0.5 text-on-highlight">
              Un solo file, nessun server, transazioni affidabili: la complessità che togli è quella che non devi più
              sorvegliare.
            </mark>
          </p>
          <p className="flex items-start gap-2 rounded-card bg-sunken p-3 font-sans text-meta text-default lg:hidden">
            <Icon name="pencil" size="xs" /> Da citare nel post su OpenTodo Read.
          </p>
          <p className="relative">
            Per anni abbiamo pensato il contrario.{' '}
            <span className="bg-selected">
              Il collo di bottiglia non è mai stato il database, ma la rete tra noi e il database.
            </span>{' '}
            Quando la rete sparisce, sparisce una classe intera di guasti.
            <span
              role="toolbar"
              aria-label="Selezione"
              className="fixed inset-x-4 bottom-6 flex items-center justify-center gap-0.5 lg:absolute lg:inset-x-auto lg:bottom-auto lg:-top-11 lg:left-[14rem] rounded-control border border-default bg-surface p-1 font-sans shadow-2"
            >
              <Button variant="ghost" size="sm">
                <Icon name="highlighter" size="sm" /> Sottolinea
              </Button>
              <Button variant="ghost" size="sm">
                <Icon name="pencil" size="sm" /> Nota
              </Button>
              <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Copia come citazione">
                <Icon name="text-quote" />
              </Button>
            </span>
          </p>
          <p>
            Non vale per tutto: con molti scrittori insieme, o dati che non stanno su una macchina, serve altro. Ma la
            maggior parte delle app non è lì, e non ci arriverà.
          </p>
        </div>
        <aside aria-label="Note" className="hidden flex-col gap-3 pt-1 lg:flex">
          <p className="flex items-start gap-2 rounded-card bg-sunken p-3 text-meta text-default">
            <Icon name="pencil" size="xs" /> Da citare nel post su OpenTodo Read.
          </p>
        </aside>
      </div>
    </div>
  )
}

export const A_Biblioteca: StoryObj = { name: 'A · Biblioteca', render: () => <Library /> }
export const B_Quaderno: StoryObj = { name: 'B · Quaderno', render: () => <Notebook /> }
export const C_Schedario: StoryObj = { name: 'C · Schedario', render: () => <Drawers /> }
export const Nell_articolo: StoryObj = { name: 'Nell’articolo (uguale per tutte)', render: () => <InTheArticle /> }
