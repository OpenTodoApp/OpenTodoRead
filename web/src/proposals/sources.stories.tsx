import type { Meta, StoryObj } from '@storybook/react-vite'
import type { ReactNode } from 'react'
import { Button, Icon, type Hue, type IconName } from '../ui'

// Proposals for the sources page: the maintainer found it "estremamente basic e limitato", and people will follow
// about 200 sources. Today it is one long list of rows (name, folder, last fetch) with no search, no way to act on many
// at once, and nothing that says how much a source writes or how much you read it. Each proposal adds the same things:
// search and filters, folders that fold, health, actions on many sources, OPML in and out, and for each source how
// much it writes and how much of it you read; and each says, in plain words, what a source is and what the numbers
// mean. They differ in what comes first. One story per alternative, at a phone and a computer width.
// Shots: `make proposal-shots NAME=sources`.
const meta: Meta = { title: 'Proposals/sources', parameters: { layout: 'fullscreen' } }
export default meta

type Source = {
  name: string
  site: string
  hue: Hue
  folder: string
  /** Articles a week, the last 8 weeks, oldest first. */
  weeks: number[]
  /** Share of its articles the person opened in the last 30 days. */
  read: number
  fetched: string
  error?: string
  every?: string
  weight?: number
}

const sources: Source[] = [
  {
    name: 'Il Post',
    site: 'ilpost.it',
    hue: 'orange',
    folder: 'Notizie',
    weeks: [61, 70, 66, 72, 69, 75, 71, 68],
    read: 0.18,
    fetched: '4 min fa',
    weight: 1,
  },
  {
    name: 'Internazionale',
    site: 'internazionale.it',
    hue: 'red',
    folder: 'Notizie',
    weeks: [30, 28, 35, 31, 29, 33, 30, 32],
    read: 0.22,
    fetched: '4 min fa',
  },
  {
    name: 'Valigia Blu',
    site: 'valigiablu.it',
    hue: 'blue',
    folder: 'Notizie',
    weeks: [6, 8, 5, 7, 9, 6, 7, 8],
    read: 0.61,
    fetched: '12 min fa',
  },
  {
    name: 'Reuters World',
    site: 'reuters.com',
    hue: 'slate',
    folder: 'Notizie',
    weeks: [140, 152, 149, 160, 155, 148, 151, 158],
    read: 0.01,
    fetched: '4 min fa',
    every: 'ogni 15 min',
  },
  {
    name: 'The Go Blog',
    site: 'go.dev',
    hue: 'cyan',
    folder: 'Tecnologia',
    weeks: [1, 0, 2, 1, 0, 1, 1, 2],
    read: 0.9,
    fetched: '1 h fa',
    weight: 2,
  },
  {
    name: 'SQLite News',
    site: 'sqlite.org',
    hue: 'teal',
    folder: 'Tecnologia',
    weeks: [0, 1, 0, 0, 1, 0, 0, 1],
    read: 1,
    fetched: '2 h fa',
  },
  {
    name: 'Hacker News: Best',
    site: 'news.ycombinator.com',
    hue: 'orange',
    folder: 'Tecnologia',
    weeks: [210, 205, 220, 214, 199, 230, 221, 216],
    read: 0.03,
    fetched: '4 min fa',
    weight: -1,
  },
  {
    name: 'Julia Evans',
    site: 'jvns.ca',
    hue: 'violet',
    folder: 'Tecnologia',
    weeks: [1, 2, 1, 0, 2, 1, 1, 1],
    read: 0.83,
    fetched: '1 h fa',
  },
  {
    name: 'Ars Technica',
    site: 'arstechnica.com',
    hue: 'red',
    folder: 'Tecnologia',
    weeks: [80, 84, 79, 88, 90, 85, 82, 86],
    read: 0.04,
    fetched: 'ieri',
    error: 'Il sito risponde 403: forse blocca i lettori. Riprovo tra un’ora.',
  },
  {
    name: 'Quanta Magazine',
    site: 'quantamagazine.org',
    hue: 'violet',
    folder: 'Scienza',
    weeks: [9, 11, 8, 10, 12, 9, 10, 11],
    read: 0.47,
    fetched: '30 min fa',
  },
  {
    name: 'Le Scienze',
    site: 'lescienze.it',
    hue: 'green',
    folder: 'Scienza',
    weeks: [14, 12, 15, 13, 16, 12, 14, 13],
    read: 0,
    fetched: '30 min fa',
  },
  {
    name: 'Small Science',
    site: 'smallscience.example',
    hue: 'lime',
    folder: 'Scienza',
    weeks: [0, 0, 0, 0, 0, 0, 0, 0],
    read: 0,
    fetched: '3 sett fa',
    error: 'Nessun articolo nuovo da 52 giorni. Il feed potrebbe essere stato spostato.',
  },
  {
    name: 'Field Notes',
    site: 'fieldnotes.example',
    hue: 'teal',
    folder: '',
    weeks: [3, 2, 4, 3, 2, 3, 4, 3],
    read: 0.72,
    fetched: '20 min fa',
  },
  {
    name: 'Weekly Dev',
    site: 'weekly.example',
    hue: 'indigo',
    folder: '',
    weeks: [1, 1, 1, 1, 1, 1, 1, 1],
    read: 0.38,
    fetched: '2 gg fa',
    error: 'Indirizzo non trovato (404).',
  },
]

const totals = { all: 214, folders: 12, broken: 3, never: 27, quiet: 9, loved: 12 }

const perWeek = (s: Source) => s.weeks[s.weeks.length - 1]
const pct = (n: number) => `${Math.round(n * 100)}%`

function Avatar({ s, size = 'md' }: { s: Source; size?: 'md' | 'lg' }) {
  return (
    <span
      aria-hidden="true"
      data-hue={s.hue}
      className={`grid shrink-0 place-items-center rounded-control bg-hue-soft font-semibold text-hue ${size === 'lg' ? 'size-12 text-h3' : 'size-8 text-meta'}`}
    >
      {s.name[0]}
    </span>
  )
}

/** Eight weeks of articles as small bars: how much a source writes, and whether it went quiet. */
function Spark({ weeks, label }: { weeks: number[]; label: string }) {
  const top = Math.max(1, ...weeks)
  return (
    <span role="img" aria-label={label} className="flex h-5 items-end gap-px">
      {weeks.map((w, i) => (
        <span
          key={i}
          className={`w-1 rounded-sm ${w === 0 ? 'bg-sunken' : 'bg-accent/60'}`}
          style={{ height: `${Math.max(12, (w / top) * 100)}%` }}
        />
      ))}
    </span>
  )
}

/** How much of a source the person reads, as a short bar: the number most people do not know about their sources. */
function Meter({ value }: { value: number }) {
  return (
    <span className="flex items-center gap-2">
      <span className="h-1.5 w-14 overflow-hidden rounded-full bg-sunken">
        <span
          className="block h-full rounded-full bg-accent"
          style={{ width: `${Math.max(value ? 6 : 0, value * 100)}%` }}
        />
      </span>
      <span className="w-9 text-meta text-muted tabular-nums">{pct(value)}</span>
    </span>
  )
}

function Health({ s }: { s: Source }) {
  return s.error ? (
    <span className="flex items-center gap-1.5 text-meta text-danger">
      <span aria-hidden="true" className="size-1.5 rounded-full bg-danger" />
      Da sistemare
    </span>
  ) : (
    <span className="flex items-center gap-1.5 text-meta text-muted">
      <span aria-hidden="true" className="size-1.5 rounded-full bg-success" />
      {s.fetched}
    </span>
  )
}

function Explain({ icon = 'book-open', title, children }: { icon?: IconName; title: string; children: ReactNode }) {
  return (
    <aside className="flex gap-3 rounded-card bg-surface p-4 shadow-1 border border-default">
      <span className="grid size-8 shrink-0 place-items-center rounded-full bg-accent-soft text-accent">
        <Icon name={icon} size="sm" />
      </span>
      <div className="flex min-w-0 flex-col gap-1">
        <p className="text-body font-semibold text-strong">{title}</p>
        <div className="text-meta text-muted">{children}</div>
      </div>
      <Button variant="ghost" size="sm" className="ui-btn--icon -mt-1 -mr-1 ml-auto" aria-label="Ho capito">
        <Icon name="x" size="sm" />
      </Button>
    </aside>
  )
}

function Search({ placeholder }: { placeholder: string }) {
  return (
    <label className="flex min-w-0 flex-1 items-center gap-2 rounded-control bg-sunken px-3 py-2 text-body">
      <Icon name="search" size="sm" className="text-muted" />
      <input
        type="search"
        aria-label={placeholder}
        placeholder={placeholder}
        className="min-w-0 flex-1 bg-transparent text-body text-default outline-none placeholder:text-faint"
      />
    </label>
  )
}

function Filters({ items }: { items: [string, number, boolean?][] }) {
  return (
    <nav aria-label="Filtri" className="-mx-4 flex gap-1.5 overflow-x-auto px-4 pb-0.5 lg:mx-0 lg:px-0">
      {items.map(([label, n, on]) => (
        <button
          key={label}
          type="button"
          aria-pressed={!!on}
          className={`flex shrink-0 cursor-pointer items-center gap-1.5 rounded-full px-3 py-1 text-meta ${on ? 'bg-accent text-on-accent' : 'bg-surface text-default border border-default hover:bg-hover'}`}
        >
          {label}
          <span className={`tabular-nums ${on ? '' : 'text-muted'}`}>{n}</span>
        </button>
      ))}
    </nav>
  )
}

function PageHead({ children }: { children?: ReactNode }) {
  return (
    <div className="flex flex-wrap items-center gap-2">
      <Button variant="ghost" size="sm" className="ui-btn--icon -ml-2 lg:hidden" aria-label="Menu">
        <Icon name="menu" />
      </Button>
      <h1 className="text-h1 text-strong">Fonti</h1>
      <span className="mt-1 text-meta text-muted tabular-nums">{totals.all}</span>
      <div className="ml-auto flex items-center gap-1.5">
        {children}
        <Button variant="ghost" size="sm" className="hidden lg:inline-flex">
          <Icon name="download" size="sm" />
          Importa OPML
        </Button>
        <Button variant="ghost" size="sm" className="hidden lg:inline-flex">
          <Icon name="upload" size="sm" />
          Esporta
        </Button>
        <Button variant="primary" size="sm">
          <Icon name="plus" size="sm" />
          Aggiungi
        </Button>
      </div>
    </div>
  )
}

/* A: Elenco con filtri (recommended). One list for all 214, made to be scanned: a search, filters that answer the
   questions you have about many sources (which are broken, which I never read, which went quiet), folders that fold,
   and per source what matters at a glance: how much it writes (eight weeks of bars), how much of it you read, and
   whether it works. Tick some, and a bar acts on all of them: move, fetch, unfollow. A first-time line says what a
   source is and what the numbers mean; every number has its words on hover. */
function List() {
  const folders = ['Notizie', 'Tecnologia', 'Scienza', '']
  const picked = new Set(['Reuters World', 'Hacker News: Best'])
  return (
    <div className="min-h-dvh bg-canvas pb-24">
      <div className="mx-auto flex max-w-[64rem] flex-col gap-4 px-4 pt-4 lg:px-8 lg:pt-8">
        <PageHead />
        <Explain title="Le fonti sono i siti e i feed che Read controlla per te">
          Ogni 30 minuti Read scarica i loro articoli nuovi. Per ogni fonte vedi <b>quanto scrive</b> (le ultime 8
          settimane), <b>quanto ne leggi</b> (gli articoli che hai aperto negli ultimi 30 giorni) e se funziona. Una
          fonte che non leggi mai è rumore: puoi smettere di seguirla o dirle di comparire meno nei tuoi 5.
        </Explain>
        <div className="flex flex-col gap-3 lg:flex-row lg:items-center">
          <Search placeholder="Cerca tra 214 fonti, per nome o indirizzo" />
          <Filters
            items={[
              ['Tutte', totals.all, true],
              ['Da sistemare', totals.broken],
              ['Mai lette', totals.never],
              ['Silenziose', totals.quiet],
            ]}
          />
        </div>
        <div className="hidden items-center gap-4 px-3 text-hint font-medium tracking-wide text-muted uppercase lg:flex">
          <span className="w-5" />
          <span className="flex-1">Fonte</span>
          <span className="w-28" data-tip="Articoli a settimana, le ultime 8 settimane">
            Scrive
          </span>
          <span className="w-24" data-tip="Quanti dei suoi articoli hai aperto negli ultimi 30 giorni">
            Ne leggi
          </span>
          <span className="w-32">Stato</span>
          <span className="w-6" />
        </div>
        {folders.map((f) => {
          const list = sources.filter((s) => s.folder === f)
          return (
            <section key={f} aria-label={f || 'Senza cartella'} className="flex flex-col">
              <h2 className="flex items-center gap-2 px-3 pt-2 pb-1 text-meta font-semibold text-default">
                <Icon name="chevron-right" size="xs" className="rotate-90 text-muted" />
                <Icon name="folder" size="sm" className="text-muted" />
                {f || 'Senza cartella'}
                <span className="font-normal text-muted tabular-nums">
                  {list.length + (f === 'Notizie' ? 38 : f === 'Tecnologia' ? 51 : 0)}
                </span>
              </h2>
              <ul className="flex flex-col divide-y [&>*]:border-default overflow-hidden rounded-card bg-surface border border-default">
                {list.map((s) => (
                  <li
                    key={s.name}
                    className={`flex items-center gap-3 px-3 py-2.5 lg:gap-4 ${picked.has(s.name) ? 'bg-selected-row' : 'hover:bg-hover'}`}
                  >
                    <input
                      type="checkbox"
                      aria-label={`Seleziona ${s.name}`}
                      defaultChecked={picked.has(s.name)}
                      className="size-4 shrink-0 accent-accent"
                    />
                    <Avatar s={s} />
                    <span className="flex min-w-0 flex-1 flex-col">
                      <span className="truncate text-body font-medium text-strong">{s.name}</span>
                      <span className="truncate text-meta text-muted">
                        <span className="lg:hidden">
                          {perWeek(s)} a sett. · ne leggi {pct(s.read)} ·{' '}
                        </span>
                        {s.error ? <span className="text-danger">{s.error}</span> : s.site}
                      </span>
                    </span>
                    <span className="hidden w-28 items-center gap-2 lg:flex">
                      <Spark weeks={s.weeks} label={`${perWeek(s)} articoli l’ultima settimana`} />
                      <span className="text-meta text-muted tabular-nums">{perWeek(s)}</span>
                    </span>
                    <span className="hidden w-24 lg:block">
                      <Meter value={s.read} />
                    </span>
                    <span className="hidden w-32 lg:block">
                      <Health s={s} />
                    </span>
                    <span className="lg:hidden">
                      {s.error && <span className="block size-2 rounded-full bg-danger" />}
                    </span>
                    <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={`Altro su ${s.name}`}>
                      <Icon name="ellipsis" size="sm" />
                    </Button>
                  </li>
                ))}
              </ul>
            </section>
          )
        })}
      </div>
      <div
        role="toolbar"
        aria-label="Azioni sulle fonti selezionate"
        className="fixed inset-x-3 bottom-3 mx-auto flex max-w-[40rem] items-center gap-1 rounded-popover bg-raised px-3 py-2 shadow-3 border border-default"
      >
        <span className="me-auto text-meta font-medium text-strong">2 selezionate</span>
        <Button variant="ghost" size="sm">
          <Icon name="folder" size="sm" />
          <span className="hidden sm:inline">Sposta</span>
        </Button>
        <Button variant="ghost" size="sm">
          <Icon name="thumbs-down" size="sm" />
          <span className="hidden sm:inline">Meno nei tuoi 5</span>
        </Button>
        <Button variant="ghost" size="sm" className="text-danger">
          <Icon name="x" size="sm" />
          Non seguire più
        </Button>
      </div>
    </div>
  )
}

/* B: Cartelle e scheda. Like a mail app: the folders on the left with what they hold and what is broken, the sources of
   a folder in the middle, and one source in full on the right, as a card that explains itself: what it wrote week by
   week, what you read of it, its last articles, and its settings in words (how often, its folder, how much room in
   your five), with "Non seguire più" at the end. On a phone the three are steps: folders, then sources, then the card. */
function Folders() {
  const s = sources[0]
  const folders: [string, number, number?][] = [
    ['Tutte', totals.all],
    ['Notizie', 42],
    ['Tecnologia', 55, 1],
    ['Scienza', 31, 1],
    ['Economia', 19],
    ['Cultura', 24],
    ['Podcast', 11],
    ['Senza cartella', 32, 1],
  ]
  return (
    <div className="flex min-h-dvh bg-canvas">
      <nav
        aria-label="Cartelle"
        className="hidden w-56 shrink-0 flex-col gap-0.5 border-r border-default px-3 pt-8 lg:flex"
      >
        {folders.map(([f, n, broken], i) => (
          <button
            key={f}
            type="button"
            aria-current={i === 1 ? 'page' : undefined}
            className={`flex items-center gap-2 rounded-control px-2 py-1.5 text-left text-body ${i === 1 ? 'bg-selected text-strong' : 'text-default hover:bg-hover'}`}
          >
            <Icon name={i === 0 ? 'rss' : 'folder'} size="sm" className="text-muted" />
            <span className="flex-1 truncate">{f}</span>
            {broken && <span role="img" aria-label="una da sistemare" className="size-1.5 rounded-full bg-danger" />}
            <span className="text-meta text-muted tabular-nums">{n}</span>
          </button>
        ))}
        <Button variant="ghost" size="sm" className="mt-2 self-start">
          <Icon name="plus" size="sm" />
          Nuova cartella
        </Button>
      </nav>
      <section
        aria-label="Notizie"
        className="hidden w-[22rem] shrink-0 flex-col gap-3 border-r border-default px-4 pt-8 lg:flex"
      >
        <div className="flex items-center gap-2">
          <h1 className="text-h2 text-strong">Notizie</h1>
          <span className="text-meta text-muted">42</span>
        </div>
        <Search placeholder="Cerca in Notizie" />
        <ul className="flex flex-col">
          {sources
            .filter((x) => x.folder === 'Notizie')
            .map((x, i) => (
              <li
                key={x.name}
                className={`flex items-center gap-3 rounded-control px-2 py-2 ${i === 0 ? 'bg-selected' : 'hover:bg-hover'}`}
              >
                <Avatar s={x} />
                <span className="flex min-w-0 flex-1 flex-col">
                  <span className="truncate text-body font-medium text-strong">{x.name}</span>
                  <span className="text-meta text-muted">
                    {perWeek(x)} a settimana · ne leggi {pct(x.read)}
                  </span>
                </span>
              </li>
            ))}
        </ul>
      </section>
      <article aria-label={s.name} className="min-w-0 flex-1 bg-surface">
        <div className="mx-auto flex max-w-[40rem] flex-col gap-6 px-5 pt-4 pb-16 lg:px-10 lg:pt-8">
          <div className="flex items-center gap-1 lg:hidden">
            <Button variant="ghost" size="sm" className="ui-btn--icon -ml-2" aria-label="Indietro">
              <Icon name="arrow-left" />
            </Button>
            <span className="text-meta text-muted">Notizie</span>
          </div>
          <header className="flex items-center gap-4">
            <Avatar s={s} size="lg" />
            <div className="flex min-w-0 flex-col">
              <h2 className="text-h1 text-strong">{s.name}</h2>
              <a className="truncate text-meta text-accent" href="#">
                {s.site}/feed
              </a>
            </div>
          </header>
          <dl className="grid grid-cols-3 gap-3">
            {[
              ['Scrive', `${perWeek(s)}`, 'articoli a settimana'],
              ['Ne leggi', pct(s.read), 'di quello che scrive'],
              ['Aggiornata', s.fetched, 'ogni 30 minuti'],
            ].map(([k, v, hint]) => (
              <div key={k} className="flex flex-col gap-0.5 rounded-card bg-sunken p-3">
                <dt className="text-hint font-medium tracking-wide text-muted uppercase">{k}</dt>
                <dd className="text-h2 text-strong tabular-nums">{v}</dd>
                <dd className="text-meta text-muted">{hint}</dd>
              </div>
            ))}
          </dl>
          <section aria-labelledby="weeks" className="flex flex-col gap-2">
            <h3 id="weeks" className="text-body font-semibold text-strong">
              Le ultime 8 settimane
            </h3>
            <div className="flex h-24 items-end gap-2">
              {s.weeks.map((w, i) => (
                <span key={i} className="flex flex-1 flex-col items-center gap-1">
                  <span
                    className="flex w-full flex-col justify-end rounded-t-sm bg-accent/25"
                    style={{ height: `${(w / 80) * 100}%` }}
                  >
                    <span className="block w-full rounded-t-sm bg-accent" style={{ height: `${s.read * 100}%` }} />
                  </span>
                </span>
              ))}
            </div>
            <p className="text-meta text-muted">
              Ogni barra è una settimana di articoli; la parte piena è quella che hai aperto. Il Post scrive molto e ne
              leggi poco: nei tuoi 5 arriva solo quello di cui parlano anche altre fonti.
            </p>
          </section>
          <section aria-labelledby="last" className="flex flex-col gap-1">
            <h3 id="last" className="text-body font-semibold text-strong">
              Gli ultimi articoli
            </h3>
            {[
              'Il governo ha approvato il decreto sulle bollette',
              'Cosa sappiamo dello sciopero dei treni di venerdì',
              'Le nuove regole per i monopattini in città',
            ].map((t, i) => (
              <p key={t} className="flex items-baseline gap-3 border-b border-default py-2 text-body">
                <span className={`flex-1 ${i === 1 ? 'text-muted' : 'text-strong'}`}>{t}</span>
                <span className="text-meta text-muted">{['06:30', 'ieri', 'mar'][i]}</span>
              </p>
            ))}
          </section>
          <section
            aria-labelledby="how"
            className="flex flex-col divide-y [&>*]:border-default rounded-card border border-default"
          >
            <h3 id="how" className="sr-only">
              Impostazioni della fonte
            </h3>
            {[
              ['Cartella', 'Notizie', 'Dove la trovi nella barra'],
              ['Controlla', 'Come le altre (30 min)', 'Più spesso per le notizie, meno per i blog'],
              ['Nei tuoi 5', 'Un po’ di più', 'Quanto spazio le dai quando Read sceglie per te'],
            ].map(([k, v, hint]) => (
              <div key={k} className="flex items-center gap-3 px-4 py-3">
                <div className="flex min-w-0 flex-1 flex-col">
                  <span className="text-body text-strong">{k}</span>
                  <span className="text-meta text-muted">{hint}</span>
                </div>
                <button
                  type="button"
                  className="flex items-center gap-1 rounded-control px-2 py-1 text-body text-default hover:bg-hover"
                >
                  {v}
                  <Icon name="chevron-right" size="xs" className="rotate-90 text-muted" />
                </button>
              </div>
            ))}
          </section>
          <div className="flex items-center gap-2">
            <Button>
              <Icon name="rotate-ccw" size="sm" />
              Controlla ora
            </Button>
            <Button variant="ghost" className="ml-auto text-danger">
              Non seguire più
            </Button>
          </div>
        </div>
      </article>
    </div>
  )
}

/* C: Prima la cura. The page opens on what needs you, as three cards in words: the sources that do not work (with why,
   and what to try), the ones you never read (unfollow all, or fewer in your five), and the ones you love (more room in
   your five). Under them, the plain list with its search and folders, compact. Taking care of 200 sources becomes a
   few minutes a month instead of scrolling. */
function Care() {
  const cards: {
    icon: IconName
    tone: string
    title: string
    n: number
    body: string
    names: string[]
    act: string
  }[] = [
    {
      icon: 'rotate-ccw',
      tone: 'bg-danger-soft text-on-danger-soft',
      title: 'Non funzionano',
      n: totals.broken,
      body: 'Read non riesce a scaricarle: un indirizzo cambiato, un sito che blocca i lettori, un feed fermo.',
      names: ['Ars Technica · 403', 'Weekly Dev · 404', 'Small Science · ferma da 52 giorni'],
      act: 'Vedi cosa fare',
    },
    {
      icon: 'eye',
      tone: 'bg-warning-soft text-on-warning-soft',
      title: 'Non le leggi mai',
      n: totals.never,
      body: 'Scrivono, ma da 30 giorni non hai aperto niente. Sono il rumore che rende la lista troppo lunga.',
      names: ['Le Scienze · 13 a settimana', 'Reuters World · 158', '25 altre'],
      act: 'Smetti di seguirle',
    },
    {
      icon: 'heart',
      tone: 'bg-success-soft text-on-success-soft',
      title: 'Le ami',
      n: totals.loved,
      body: 'Ne apri quasi tutto. Dai loro più spazio nei tuoi 5, così non te le perdi nei giorni pieni.',
      names: ['SQLite News · 100%', 'The Go Blog · 90%', 'Julia Evans · 83%'],
      act: 'Più spazio nei tuoi 5',
    },
  ]
  return (
    <div className="min-h-dvh bg-canvas pb-16">
      <div className="mx-auto flex max-w-[64rem] flex-col gap-5 px-4 pt-4 lg:px-8 lg:pt-8">
        <PageHead />
        <p className="max-w-[44rem] text-body text-muted">
          Segui {totals.all} fonti in {totals.folders} cartelle: nell’ultima settimana hanno scritto 1.840 articoli e ne
          hai aperti 63. Ecco dove puoi migliorare quello che arriva.
        </p>
        <div className="grid gap-3 lg:grid-cols-3">
          {cards.map((c) => (
            <section
              key={c.title}
              aria-label={c.title}
              className="flex flex-col gap-3 rounded-card bg-surface p-4 border border-default"
            >
              <div className="flex items-center gap-2">
                <span className={`grid size-8 place-items-center rounded-full ${c.tone}`}>
                  <Icon name={c.icon} size="sm" />
                </span>
                <h2 className="text-h3 text-strong">{c.title}</h2>
                <span className="ml-auto text-h2 text-strong tabular-nums">{c.n}</span>
              </div>
              <p className="text-meta text-muted">{c.body}</p>
              <ul className="flex flex-col gap-1 text-meta text-default">
                {c.names.map((n) => (
                  <li key={n} className="truncate">
                    {n}
                  </li>
                ))}
              </ul>
              <Button size="sm" className="mt-auto self-start">
                {c.act}
              </Button>
            </section>
          ))}
        </div>
        <div className="flex flex-col gap-3 pt-2 lg:flex-row lg:items-center">
          <Search placeholder="Cerca tra 214 fonti" />
          <Filters
            items={[
              ['Tutte', totals.all, true],
              ['Notizie', 42],
              ['Tecnologia', 55],
              ['Scienza', 31],
              ['Altre', 86],
            ]}
          />
        </div>
        <ul className="flex flex-col divide-y [&>*]:border-default overflow-hidden rounded-card bg-surface border border-default">
          {sources.slice(0, 9).map((s) => (
            <li key={s.name} className="flex items-center gap-3 px-3 py-2 hover:bg-hover">
              <Avatar s={s} />
              <span className="min-w-0 flex-1 truncate text-body text-strong">{s.name}</span>
              <span className="hidden text-meta text-muted lg:inline">{s.folder || 'Senza cartella'}</span>
              <span className="hidden lg:block">
                <Spark weeks={s.weeks} label={`${perWeek(s)} articoli l’ultima settimana`} />
              </span>
              <Meter value={s.read} />
              {s.error && <span role="img" aria-label="Da sistemare" className="size-2 rounded-full bg-danger" />}
            </li>
          ))}
        </ul>
      </div>
    </div>
  )
}

/* D: Tutto insieme (pushed further, recommended now). The three ideas in one page. On top, one line in words about
   your sources and three small "care" tiles you can open (do not work, never read, you love). Then the list of A, with
   its search, filters and folders. A tap on a source opens its card from B beside the list (over it on a phone), so you
   never leave the page. Every number explains itself on hover, and the card says in a sentence what Read does with
   this source and what you could change. */
function Together() {
  const s = sources[0]
  const tiles: [IconName, string, number, string][] = [
    ['rotate-ccw', 'Non funzionano', totals.broken, 'bg-danger-soft text-on-danger-soft'],
    ['eye', 'Non le leggi mai', totals.never, 'bg-warning-soft text-on-warning-soft'],
    ['heart', 'Le ami', totals.loved, 'bg-success-soft text-on-success-soft'],
  ]
  return (
    <div className="flex min-h-dvh bg-canvas">
      <div className="flex min-w-0 flex-1 flex-col gap-4 px-4 pt-4 pb-16 lg:px-8 lg:pt-8">
        <PageHead />
        <p className="max-w-[46rem] text-body text-muted">
          Segui <b className="text-strong">{totals.all} fonti</b>. Nell’ultima settimana hanno scritto{' '}
          <b className="text-strong">1.840 articoli</b>; ne hai aperti <b className="text-strong">63</b>, quasi tutti da
          20 fonti. Le altre sono soprattutto rumore: qui sotto vedi quali.
        </p>
        <div className="grid grid-cols-3 gap-2">
          {tiles.map(([icon, label, n, tone]) => (
            <button
              key={label}
              type="button"
              className="flex cursor-pointer flex-col items-start gap-2 rounded-card border border-default bg-surface p-3 text-left hover:bg-hover lg:flex-row lg:items-center"
            >
              <span className={`grid size-8 shrink-0 place-items-center rounded-full ${tone}`}>
                <Icon name={icon} size="sm" />
              </span>
              <span className="flex flex-col">
                <span className="text-h2 leading-none text-strong tabular-nums">{n}</span>
                <span className="text-meta text-muted">{label}</span>
              </span>
            </button>
          ))}
        </div>
        <div className="flex flex-col gap-3 lg:flex-row lg:items-center">
          <Search placeholder="Cerca tra 214 fonti" />
          <Filters
            items={[
              ['Tutte', totals.all, true],
              ['Notizie', 42],
              ['Tecnologia', 55],
              ['Scienza', 31],
              ['Altre', 86],
            ]}
          />
        </div>
        <ul className="flex flex-col divide-y [&>*]:border-default overflow-hidden rounded-card border border-default bg-surface">
          {sources.slice(0, 10).map((x, i) => (
            <li
              key={x.name}
              className={`flex items-center gap-3 px-3 py-2.5 ${i === 0 ? 'bg-selected-row' : 'hover:bg-hover'}`}
            >
              <Avatar s={x} />
              <span className="flex min-w-0 flex-1 flex-col">
                <span className="truncate text-body font-medium text-strong">{x.name}</span>
                <span className="truncate text-meta text-muted">
                  {x.error ? (
                    <span className="text-danger">{x.error}</span>
                  ) : (
                    `${x.folder || 'Senza cartella'} · ${x.site}`
                  )}
                </span>
              </span>
              <span className="hidden xl:block">
                <Spark weeks={x.weeks} label={`${perWeek(x)} articoli l’ultima settimana`} />
              </span>
              <Meter value={x.read} />
            </li>
          ))}
        </ul>
      </div>
      <aside
        aria-label={s.name}
        className="fixed inset-0 z-10 flex flex-col gap-5 overflow-y-auto bg-surface px-5 pt-4 pb-10 lg:static lg:w-[26rem] lg:shrink-0 lg:border-l lg:border-default lg:pt-8"
      >
        <div className="flex items-center gap-3">
          <Avatar s={s} size="lg" />
          <div className="flex min-w-0 flex-1 flex-col">
            <h2 className="text-h2 text-strong">{s.name}</h2>
            <span className="truncate text-meta text-muted">{s.site} · Notizie</span>
          </div>
          <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Chiudi">
            <Icon name="x" />
          </Button>
        </div>
        <p className="rounded-card bg-sunken p-3 text-meta text-default">
          <b>In breve:</b> scrive tanto (circa 10 articoli al giorno) e ne apri meno di uno su cinque. Nei tuoi 5 arriva
          solo quando la stessa notizia è anche su altre fonti. Se ti basta così, va bene; se no, puoi dargli meno
          spazio.
        </p>
        <div className="flex h-20 items-end gap-1.5">
          {s.weeks.map((w, i) => (
            <span
              key={i}
              className="flex flex-1 flex-col justify-end rounded-t-sm bg-accent/25"
              style={{ height: `${(w / 80) * 100}%` }}
            >
              <span className="block w-full rounded-t-sm bg-accent" style={{ height: `${s.read * 100}%` }} />
            </span>
          ))}
        </div>
        <p className="-mt-3 text-hint text-muted">8 settimane · pieno: quello che hai aperto</p>
        <div className="flex flex-col divide-y [&>*]:border-default rounded-card border border-default">
          {[
            ['Nei tuoi 5', 'Come le altre', 'Di più · Come le altre · Di meno · Mai'],
            ['Controlla', 'Ogni 30 minuti', 'Quando hai scelto per tutte'],
            ['Cartella', 'Notizie', ''],
          ].map(([k, v, hint]) => (
            <div key={k} className="flex items-center gap-3 px-3 py-2.5">
              <span className="flex min-w-0 flex-1 flex-col">
                <span className="text-body text-strong">{k}</span>
                {hint && <span className="text-meta text-muted">{hint}</span>}
              </span>
              <span className="text-body text-default">{v}</span>
              <Icon name="chevron-right" size="xs" className="rotate-90 text-muted" />
            </div>
          ))}
        </div>
        <div className="flex gap-2">
          <Button>
            <Icon name="list" size="sm" />I suoi articoli
          </Button>
          <Button variant="ghost" className="ml-auto text-danger">
            Non seguire più
          </Button>
        </div>
      </aside>
    </div>
  )
}

/* Aggiungi una fonte: following a source is a decision, so Read shows it before you take it. Paste a site, a feed or a
   name; Read finds the feed, says in words how much it writes and what about, shows its last articles, guesses a
   folder from the ones you have, and says what will happen ("about 6 articles a day; you will see them in Da leggere,
   and in your five only when they stand out"). A few sources like it are suggested from what it found. */
function Add() {
  const last = [
    ['Perché i treni regionali arrivano in ritardo', 'ieri'],
    ['Il prezzo dell’energia spiegato in cinque grafici', 'ieri'],
    ['Una giornata con chi ripara le dighe', 'mar'],
  ]
  return (
    <div className="grid min-h-dvh place-items-start bg-scrim/40 lg:place-items-center">
      <section
        role="dialog"
        aria-label="Aggiungi una fonte"
        className="flex w-full flex-col gap-5 bg-surface p-5 lg:max-w-[38rem] lg:rounded-surface lg:border lg:border-default lg:p-7 lg:shadow-3"
      >
        <div className="flex items-center gap-2">
          <h1 className="text-h2 text-strong">Aggiungi una fonte</h1>
          <Button variant="ghost" size="sm" className="ui-btn--icon ml-auto" aria-label="Chiudi">
            <Icon name="x" />
          </Button>
        </div>
        <label className="flex items-center gap-2 rounded-control border border-default px-3 py-2">
          <Icon name="search" size="sm" className="text-muted" />
          <input
            defaultValue="valigiablu.it"
            aria-label="Sito, feed o nome"
            className="min-w-0 flex-1 bg-transparent text-body text-default outline-none"
          />
          <span className="flex items-center gap-1 text-meta text-success">
            <Icon name="check" size="xs" />
            Feed trovato
          </span>
        </label>
        <div className="flex items-start gap-3">
          <Avatar s={sources[2]} size="lg" />
          <div className="flex min-w-0 flex-col gap-1">
            <p className="text-h3 text-strong">Valigia Blu</p>
            <p className="text-meta text-muted">
              Giornalismo di approfondimento su politica, clima e diritti. Scrive <b>circa 1 articolo al giorno</b>,
              lunghi (12 minuti in media).
            </p>
          </div>
        </div>
        <ul className="flex flex-col">
          {last.map(([t, d]) => (
            <li key={t} className="flex items-baseline gap-3 border-b border-default py-2 text-body">
              <span className="flex-1 text-strong">{t}</span>
              <span className="text-meta text-muted">{d}</span>
            </li>
          ))}
        </ul>
        <div className="flex flex-col gap-2 rounded-card bg-sunken p-3 text-meta text-default">
          <p className="flex items-start gap-2">
            <Icon name="inbox" size="sm" className="mt-0.5 shrink-0 text-muted" />I suoi articoli arriveranno in Da
            leggere, nella cartella <b>Notizie</b> (ce l’hanno già Il Post e Internazionale).
          </p>
          <p className="flex items-start gap-2">
            <Icon name="sparkles" size="sm" className="mt-0.5 shrink-0 text-muted" />
            Nei tuoi 5 compariranno quando una notizia è anche altrove o quando riprendono qualcosa che hai conservato.
          </p>
        </div>
        <div className="flex flex-col gap-2">
          <p className="text-hint font-medium tracking-wide text-muted uppercase">Fonti che cita spesso</p>
          <div className="flex flex-wrap gap-2">
            {['Il Tascabile', 'Pagella Politica', 'Altreconomia'].map((n) => (
              <button
                key={n}
                type="button"
                className="flex items-center gap-1.5 rounded-full border border-default px-3 py-1 text-meta text-default hover:bg-hover"
              >
                <Icon name="plus" size="xs" />
                {n}
              </button>
            ))}
          </div>
        </div>
        <div className="flex justify-end gap-2">
          <Button variant="ghost">Annulla</Button>
          <Button variant="primary">Segui Valigia Blu</Button>
        </div>
      </section>
    </div>
  )
}

export const A_Elenco_con_filtri: StoryObj = { name: 'A · Elenco con filtri', render: () => <List /> }
export const B_Cartelle_e_scheda: StoryObj = { name: 'B · Cartelle e scheda', render: () => <Folders /> }
export const C_Prima_la_cura: StoryObj = { name: 'C · Prima la cura', render: () => <Care /> }
export const D_Tutto_insieme: StoryObj = { name: 'D · Tutto insieme', render: () => <Together /> }
export const Aggiungi_una_fonte: StoryObj = { name: 'Aggiungi una fonte', render: () => <Add /> }
