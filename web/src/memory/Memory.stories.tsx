import type { Meta, StoryObj } from '@storybook/react-vite'
import type { Dossier, Kept, Mark } from '../api'
import { en, it as words } from '../i18n/words'
import { items, NOW } from '../proposals/api-fixtures'
import { KeptPanel } from '../reader/KeptMenu'
import { DossierView } from './Dossier'
import { ImportSaved } from './ImportSaved'
import { KeepPage } from './KeepPage'
import { KeptBar } from './KeptBar'
import { KeptView } from './KeptView'
import { SharePage } from './SharePage'
import { QuotePicture } from './QuotePicture'
import { KeptLine } from '../library/LibraryRow'
import { Places } from './MemoryList'
import { Sitting } from './Sitting'

// The memory as "Biblioteca", the design the maintainer chose (Proposals/memory, A), piece by piece.
const meta: Meta = { title: 'Memory/Biblioteca', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const ago = (h: number) => new Date(NOW - h * 3_600_000).toISOString()

const collections = [
  'Europa',
  'Scienza',
  'Scienza/Animali',
  'Scienza/Spazio',
  'Tecnologia',
  'Tecnologia/Database',
  'Tecnologia/Go',
]

const kept: Kept[] = [
  {
    id: 1,
    url: 'https://example.org/sqlite',
    title: 'Perché SQLite basta per la maggior parte delle app',
    source: 'Field Notes',
    published: ago(30),
    category: 'Tecnologia/Database',
    collections: ['Tecnologia/Database'],
    keptAt: ago(2),
    marks: [
      {
        id: 1,
        quote:
          'Un solo file, nessun server, transazioni affidabili: la complessità che togli è quella che non devi più sorvegliare.',
        at: 81,
        note: 'Da citare nel post su OpenTodo Read.',
        createdAt: ago(2),
        keptId: 1,
      },
    ],
    markCount: 2,
    noteCount: 1,
  },
  {
    id: 2,
    url: 'https://example.org/corvi',
    title: 'I corvi ricordano i volti per anni, e lo insegnano ai piccoli',
    source: 'Quanta Magazine',
    published: ago(50),
    category: 'Scienza/Animali',
    collections: ['Scienza/Animali'],
    placedBy: 'ai',
    keptAt: ago(26),
    marks: [
      {
        id: 3,
        quote: 'Gli uccelli che non avevano mai visto la maschera la sgridavano comunque: l’avevano imparato.',
        at: 0,
        createdAt: ago(26),
        keptId: 2,
      },
    ],
    markCount: 1,
    noteCount: 1,
  },
  {
    id: 3,
    url: 'https://example.org/go',
    title: 'Go 1.26: cosa cambia per i server',
    source: 'The Go Blog',
    published: ago(140),
    category: '',
    collections: [],
    keptAt: ago(120),
    marks: [],
    markCount: 0,
    noteCount: 0,
  },
]

export const List: StoryObj = {
  render: () => (
    <div className="flex min-h-dvh bg-canvas">
      <nav className="hidden w-56 shrink-0 border-r border-default px-3 pt-6 lg:block">
        <Places words={words} collections={collections} unplaced at="" onAll={nothing} onCollection={nothing} />
      </nav>
      <ul className="flex max-w-[44rem] flex-1 flex-col px-6 pt-4">
        {kept.map((k, i) => (
          <KeptLine
            key={k.id}
            words={words}
            kept={k}
            lang="it"
            now={NOW}
            active={i === 0}
            marked
            onOpen={nothing}
            onChanged={nothing}
          />
        ))}
      </ul>
    </div>
  ),
}

/** Many chosen at once. */
export const Choosing: StoryObj = {
  name: 'Scelta di molte cose',
  render: () => (
    <div className="flex min-h-dvh flex-col bg-surface lg:h-dvh">
      <ul className="page w-full flex-1">
        {kept.map((k, i) => (
          <KeptLine
            key={k.id}
            words={words}
            kept={k}
            lang="it"
            now={NOW}
            active={false}
            tick={{ on: i < 2 }}
            onPick={nothing}
            onOpen={nothing}
            onChanged={nothing}
          />
        ))}
      </ul>
      <KeptBar
        words={words}
        ids={new Set(kept.slice(0, 2).map((k) => k.id))}
        shown={kept}
        collections={collections}
        onAll={nothing}
        onDo={async () => true}
        onDone={nothing}
      />
    </div>
  ),
}

/** What an article's bookmark opens once it is kept: as in the menu of a computer. */
export const FromTheArticle: StoryObj = {
  name: 'Dal segnalibro di un articolo',
  render: () => (
    <main className="min-h-dvh bg-surface p-4">
      <div className="w-80 rounded-card border border-default bg-pop p-1 shadow-2">
        <KeptPanel
          words={words}
          kept={{ ...kept[0], note: 'Il pezzo che spiega meglio perché un solo file basta.' }}
          collections={collections}
          onCollect={async () => true}
          onNote={nothing}
          onMark={nothing}
          onShare={nothing}
          onForget={nothing}
        />
      </div>
    </main>
  ),
}

export const Page: StoryObj = {
  render: () => (
    <article className="min-h-dvh bg-surface">
      <KeptView
        words={words}
        kept={{
          ...kept[0],
          note: 'Il pezzo che spiega meglio perché un solo file basta.',
          content:
            '<p>Abbiamo riportato tre servizi su SQLite e il pager ha smesso di suonare di notte. Un solo file, nessun server, transazioni affidabili: la complessità che togli è quella che non devi più sorvegliare.</p><p>Per anni abbiamo pensato il contrario. Il collo di bottiglia non è mai stato il database, ma la rete tra noi e il database.</p>',
          marks: [
            kept[0].marks[0],
            {
              id: 2,
              quote: 'Il collo di bottiglia non è mai stato il database, ma la rete tra noi e il database.',
              at: 200,
              createdAt: ago(2),
              keptId: 1,
            },
          ],
        }}
        lang="it"
        collections={collections}
        onBack={nothing}
        onCollect={async () => true}
        onNote={nothing}
        onForget={nothing}
        onMark={nothing}
        onMarkNote={nothing}
        onUnmark={nothing}
      />
    </article>
  ),
}

/** The ways out of something kept, its page shared. */
export const Out: StoryObj = {
  render: () => (
    <SharePage
      words={words}
      kept={{
        ...kept[0],
        page: { url: 'https://read.example.org/shared/Zk3vQ8sT1nB6yW4cR9pL2mHx7uJ5dF0aG3eK8oV1iC6t', since: ago(1) },
      }}
      onShare={async () => {}}
      onClose={nothing}
    />
  ),
}

/** A highlight as a picture. */
export const Picture: StoryObj = {
  render: () => (
    <QuotePicture
      words={words}
      quote={kept[0].marks[0].quote}
      from={{ title: kept[0].title, source: kept[0].source }}
      onClose={nothing}
    />
  ),
}

/** The page of a video, as a Reader library brings it: its player above what is said, whose times play it. */
export const KeptVideo: StoryObj = {
  render: () => (
    <article className="min-h-dvh bg-surface">
      <KeptView
        words={en}
        kept={{
          ...kept[0],
          title: 'How tides work',
          source: 'youtube.com',
          url: 'https://www.youtube.com/watch?v=abcdefghijk',
          author: 'Coast Channel',
          category: 'Readwise/sea',
          collections: ['Readwise/sea'],
          published: undefined,
          marks: [],
          video: 'https://www.youtube-nocookie.com/embed/abcdefghijk',
          picture: `data:image/svg+xml,${encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 480 360"><rect width="480" height="360" fill="steelblue"/><circle cx="340" cy="110" r="46" fill="white" opacity=".6"/><path d="M0 250q120-50 240 0t240 0v110H0z" fill="darkslategray"/></svg>')}`,
          content:
            '<p data-at="0" data-clock="0:00">Stand on a beach for a day and you will see the water come in, and go out, twice. Nobody pushes it. The moon is far away, and still it moves every sea there is.</p><p data-at="42" data-clock="0:42">The sea on the side of the moon is pulled a little more than the ground under it. On the other side the ground is pulled more than the sea. So there are two swells, and we turn under both.</p><p data-at="96" data-clock="1:36">When the sun is in line with the moon the two pull together, and the tide is higher.</p>',
        }}
        lang="en"
        collections={collections}
        onBack={nothing}
        onCollect={async () => true}
        onNote={nothing}
        onForget={nothing}
        onMark={nothing}
        onMarkNote={nothing}
        onUnmark={nothing}
      />
    </article>
  ),
}

/** A web page whose text could not be read: its title and link, and a way to try again. */
export const LinkOnly: StoryObj = {
  render: () => (
    <article className="min-h-dvh bg-surface">
      <KeptView
        words={words}
        kept={{
          ...kept[2],
          title: 'Il porto si sveglia prima della città',
          source: 'costa.example',
          published: undefined,
          linkOnly: true,
        }}
        lang="it"
        collections={collections}
        onBack={nothing}
        onCollect={async () => true}
        onNote={nothing}
        onForget={nothing}
        onRead={async () => {}}
        onMark={nothing}
        onMarkNote={nothing}
        onUnmark={nothing}
      />
    </article>
  ),
}

/** A link brought in from another app, whose page has not been read yet. */
export const Waiting: StoryObj = {
  render: () => (
    <article className="min-h-dvh bg-surface">
      <KeptView
        words={words}
        kept={{
          ...kept[2],
          title: 'Il porto si sveglia prima della città',
          source: 'costa.example',
          published: undefined,
          category: 'Pocket/mare',
          collections: ['Pocket/mare'],
          linkOnly: true,
          waiting: true,
        }}
        lang="it"
        collections={collections}
        onBack={nothing}
        onCollect={async () => true}
        onNote={nothing}
        onForget={nothing}
        onRead={async () => {}}
        onMark={nothing}
        onMarkNote={nothing}
        onUnmark={nothing}
      />
    </article>
  ),
}

// Going back over a few highlights (Proposals/review, A).
const again: Mark[] = [
  { ...kept[0].marks[0], id: 41, title: 'Il Gattopardo', quote: 'Bisogna che tutto cambi.', hide: [2, 3] },
  { ...kept[0].marks[0], id: 42, title: kept[0].title },
]
const sitting = (marks: Mark[]) => (
  <Sitting words={words} marks={marks} onAnswer={nothing} onAsk={nothing} onRead={nothing} onClose={nothing} />
)

/** One highlight, and how soon it should come back. */
export const GoingBack: StoryObj = { render: () => sitting(again.slice(1)) }

/** One with words the person wants to be asked. */
export const Asked: StoryObj = { render: () => sitting(again) }

/** The end. */
export const NothingMore: StoryObj = { render: () => sitting([]) }

/** Keeping any web page by its address. */
export const KeepAPage: StoryObj = {
  render: () => <KeepPage words={words} onKept={nothing} onImported={nothing} onClose={nothing} />,
}

/** What a file of Pocket holds, before anything is brought in. */
export const ImportAFile: StoryObj = {
  render: () => (
    <ImportSaved
      words={words}
      files={[new File([], 'pocket.zip')]}
      found={{
        from: 'Pocket',
        found: 3012,
        added: 2990,
        withText: 0,
        later: 0,
        skipped: 0,
        feed: 0,
        waiting: 0,
        books: 0,
        booksAdded: 0,
        highlightsAdded: 0,
      }}
      onImported={nothing}
      onClose={nothing}
    />
  ),
}

/** A whole Reader library, from its two files: what was still to read goes under Later, and what only passed through its
 * feeds stays out. */
export const ImportALibrary: StoryObj = {
  render: () => (
    <ImportSaved
      words={words}
      files={[new File([], 'library.csv'), new File([], 'library.zip')]}
      found={{
        from: 'Readwise',
        found: 412,
        added: 397,
        withText: 405,
        later: 148,
        skipped: 6,
        feed: 9120,
        waiting: 0,
        books: 0,
        booksAdded: 0,
        highlightsAdded: 0,
      }}
      onImported={nothing}
      onClose={nothing}
    />
  ),
}

/** Only the .zip of a Reader library was chosen: Read asks for the .csv that goes with it. */
export const ImportNoList: StoryObj = {
  beforeEach: () => {
    const real = window.fetch
    window.fetch = (input, init) =>
      String(input).includes('/memory/import/preview')
        ? Promise.resolve(Response.json({ error: { code: 'reader_list', message: '' } }, { status: 400 }))
        : String(input).includes('/memory/import/parts')
          ? Promise.resolve(Response.json({ upload: 'zip', size: 0 }))
          : real(input, init)
    return () => {
      window.fetch = real
    }
  },
  render: () => (
    <ImportSaved words={words} files={[new File([], 'library.zip')]} onImported={nothing} onClose={nothing} />
  ),
}

const large = [new File([new Uint8Array(20 * 1024 * 1024)], 'library.zip')]

/** A large library on its way to the server, in parts. */
export const ImportSending: StoryObj = {
  beforeEach: () => {
    const real = window.fetch
    const part = 8 * 1024 * 1024
    window.fetch = (input, init) => {
      if (!String(input).includes('/memory/import/parts')) return real(input, init)
      return String(input).includes('upload=')
        ? new Promise(() => {})
        : Promise.resolve(Response.json({ upload: 'zip', size: part }))
    }
    return () => {
      window.fetch = real
    }
  },
  render: () => <ImportSaved words={words} files={large} onImported={nothing} onClose={nothing} />,
}

/** What is in front of the server refuses even a small part of the file. */
export const ImportRefused: StoryObj = {
  beforeEach: () => {
    const real = window.fetch
    window.fetch = (input, init) =>
      String(input).includes('/memory/import/parts')
        ? Promise.resolve(new Response('<h1>413</h1>', { status: 413 }))
        : real(input, init)
    return () => {
      window.fetch = real
    }
  },
  render: () => (
    <ImportSaved words={words} files={[new File([], 'library.zip')]} onImported={nothing} onClose={nothing} />
  ),
}

/** What the clippings of a Kindle hold. */
export const ImportClippings: StoryObj = {
  render: () => (
    <ImportSaved
      words={words}
      files={[new File([], 'My Clippings.txt')]}
      found={{
        from: 'Kindle',
        found: 0,
        added: 0,
        withText: 0,
        later: 0,
        skipped: 0,
        feed: 0,
        waiting: 0,
        books: 41,
        booksAdded: 38,
        highlightsAdded: 1204,
      }}
      onImported={nothing}
      onClose={nothing}
    />
  ),
}

/** A book whose highlights came from a Kindle: they are all its text. */
export const ABook: StoryObj = {
  render: () => {
    const quotes = [
      'Se vogliamo che tutto rimanga come è, bisogna che tutto cambi.',
      'Noi fummo i Gattopardi, i Leoni; quelli che ci sostituiranno saranno gli sciacalletti, le iene.',
      'Finché c’è morte c’è speranza.',
    ]
    return (
      <article className="min-h-screen bg-surface">
        <KeptView
          words={words}
          lang="it"
          collections={collections}
          kept={{
            ...kept[0],
            id: 30,
            itemId: undefined,
            url: '',
            title: 'Il Gattopardo',
            author: 'Giuseppe Tomasi di Lampedusa',
            source: 'Kindle',
            category: 'Kindle',
            collections: ['Kindle'],
            published: undefined,
            note: '',
            onlyHighlights: true,
            content: quotes.map((q) => `<p>${q}</p>`).join('\n'),
            marks: quotes.map((quote, i) => ({
              id: 300 + i,
              quote,
              at: quotes.slice(0, i).join(' ').length + (i ? 1 : 0),
              note: i === 0 ? 'Tancredi, non il Principe.' : undefined,
              createdAt: kept[0].keptAt,
              keptId: 30,
            })),
          }}
          onBack={nothing}
          onCollect={async () => true}
          onNote={nothing}
          onForget={nothing}
          onMark={nothing}
          onMarkNote={nothing}
          onUnmark={nothing}
        />
      </article>
    )
  },
}

// Asking the memory what you know of a subject (Proposals/ask-memory, A · Il dossier).
const month = (m: number) => new Date(NOW - m * 30 * 24 * 3_600_000).toISOString()
const sqlite: Kept[] = [
  { ...kept[0], keptAt: month(9), markCount: 2, noteCount: 1 },
  {
    ...kept[2],
    id: 4,
    title: 'SQLite in produzione, tre anni dopo',
    source: 'Ben Johnson',
    category: 'Tecnologia/Database',
    collections: ['Tecnologia/Database'],
    keptAt: month(1),
    markCount: 1,
  },
  {
    ...kept[2],
    id: 5,
    title: 'Backup continui per SQLite',
    source: 'Fly Blog',
    category: 'Tecnologia/Database',
    collections: ['Tecnologia/Database'],
    keptAt: month(6),
    markCount: 1,
  },
  {
    ...kept[2],
    id: 6,
    title: 'Postgres o SQLite? Dipende da quante macchine hai',
    source: 'Changelog',
    keptAt: month(0),
  },
]
const dossier: Dossier = {
  subject: 'SQLite',
  kept: sqlite,
  quotes: [
    { ...kept[0].marks[0], title: sqlite[0].title, createdAt: month(9) },
    {
      id: 7,
      quote: 'Con WAL i lettori non bloccano più chi scrive: per un’app con un solo server è quasi sempre abbastanza.',
      note: 'Attivato in Read: busy_timeout 5s.',
      at: 0,
      createdAt: month(1),
      keptId: 4,
      title: sqlite[1].title,
    },
    {
      id: 8,
      quote: 'Litestream copia ogni pagina scritta su un bucket: il backup smette di essere un evento.',
      at: 0,
      createdAt: month(6),
      keptId: 5,
      title: sqlite[2].title,
    },
    {
      id: 2,
      quote: 'Il collo di bottiglia non è mai stato il database, ma la rete tra noi e il database.',
      at: 200,
      createdAt: month(9),
      keptId: 1,
      title: sqlite[0].title,
    },
  ],
  categories: [
    { path: 'Tecnologia/Database', n: 3 },
    { path: 'Tecnologia', n: 1 },
  ],
  counts: { kept: 4, quotes: 4, notes: 2 },
  first: month(9),
  last: month(0),
  fresh: [
    {
      ...items[1],
      id: 901,
      title: 'SQLite 3.48 porta JSONB e indici più veloci',
      source: 'SQLite News',
      published: ago(20),
    },
    {
      ...items[2],
      id: 902,
      title: 'Un database per ogni utente: Turso racconta un anno in produzione',
      source: 'Changelog',
      published: ago(40),
    },
  ],
  ai: true,
  answer:
    'Per te SQLite è la scelta giusta quando c’è una macchina sola: hai sottolineato che toglie complessità da sorvegliare [1] e che il vero limite è la rete, non il database. Con WAL hai risolto i lettori che bloccavano chi scrive, e l’hai attivato in Read [2]. Per il backup continuo hai solo l’articolo su Litestream [3].',
  cited: [
    { n: 1, id: 1, title: sqlite[0].title, source: sqlite[0].source },
    { n: 2, id: 4, title: sqlite[1].title, source: sqlite[1].source },
    { n: 3, id: 5, title: sqlite[2].title, source: sqlite[2].source },
  ],
}

const dossierProps = {
  words,
  lang: 'it',
  onAsk: nothing,
  onAnswer: nothing,
  onBack: nothing,
  onMenu: nothing,
  onOpenKept: nothing,
  onOpenItem: nothing,
  onCategory: nothing,
}

export const Ask: StoryObj = {
  name: 'Cosa so di…',
  render: () => (
    <div className="page flex min-h-dvh max-lg:p-0">
      <DossierView {...dossierProps} subject="SQLite" dossier={dossier} />
    </div>
  ),
}

export const AskWithoutAnswer: StoryObj = {
  name: 'Cosa so di… (prima della risposta)',
  render: () => (
    <div className="page flex min-h-dvh max-lg:p-0">
      <DossierView {...dossierProps} subject="SQLite" dossier={{ ...dossier, answer: undefined, cited: undefined }} />
    </div>
  ),
}

export const AskWithoutAI: StoryObj = {
  name: 'Cosa so di… (senza AI)',
  render: () => (
    <div className="page flex min-h-dvh max-lg:p-0">
      <DossierView
        {...dossierProps}
        subject="SQLite"
        dossier={{ ...dossier, ai: false, answer: undefined, cited: undefined }}
      />
    </div>
  ),
}

export const AskNothing: StoryObj = {
  name: 'Cosa so di… (niente)',
  render: () => (
    <div className="page flex min-h-dvh max-lg:p-0">
      <DossierView
        {...dossierProps}
        subject="Zebrafish"
        dossier={{
          ...dossier,
          subject: 'Zebrafish',
          kept: [],
          quotes: [],
          categories: [],
          counts: { kept: 0, quotes: 0, notes: 0 },
          first: undefined,
          last: undefined,
          fresh: [
            {
              ...items[3],
              id: 903,
              title: 'Lo zebrafish rigenera il cuore: cosa sappiamo',
              source: 'Quanta Magazine',
              published: ago(30),
            },
          ],
          answer: undefined,
        }}
      />
    </div>
  ),
}
