import type { Meta, StoryObj } from '@storybook/react-vite'
import type { ReactNode } from 'react'
import { api, type Item, type Kept, type Source, type State } from '../api'
import { it as words } from '../i18n/words'
import { NOW } from '../proposals/api-fixtures'
import { MonthPick, type Narrow } from '../reader/Narrow'
import type { Tab } from '../reader/route'
import { KeptFront } from './KeptPane'
import { LibraryPage } from './LibraryPage'
import type { Decide } from '../reader/ItemRow'
import { LibraryRow } from './LibraryRow'

// Every article in one place ("Libreria", proposal A of Proposals/library, chosen by the maintainer), with a library of
// some weeks, one of two articles and an empty one.
const meta: Meta = { title: 'Library/Libreria', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const ago = (hours: number) => new Date(NOW - hours * 3_600_000).toISOString()

const article = (
  id: number,
  title: string,
  source: string,
  minutes: number,
  state: State,
  hours: number,
  more?: Partial<Item>,
): Item => ({
  id,
  title,
  source,
  sourceId: source,
  url: `https://example.org/${id}`,
  summary: '',
  published: ago(hours + 6),
  labels: [],
  minutes,
  state,
  read: state === 'read' || state === 'skipped',
  readAt: state === 'read' || state === 'skipped' ? ago(hours) : undefined,
  later: state === 'later' ? 'someday' : undefined,
  touched: ago(hours),
  ...more,
})

const some: Item[] = [
  article(1, 'Perché i ponti romani sono ancora in piedi', 'Il Post', 9, 'started', 1, { left: 5 }),
  article(2, 'La biblioteca che presta attrezzi', 'Il Post', 5, 'later', 2),
  article(3, 'Una settimana senza notifiche', 'Doppiozero', 6, 'read', 3),
  article(4, 'SQLite, vent’anni dopo: come si mantiene un file che usano tutti', 'Quanta Magazine', 14, 'read', 26, {
    kept: 9,
    keptIn: 'Tecnologia/Database',
  }),
  article(5, 'Dieci cose da non comprare', 'Doppiozero', 3, 'skipped', 28),
  article(6, 'Il faro di Capo Sant’Elia', 'Voci di mare', 0, 'started', 30, {
    enclosureUrl: '/sound.mp3',
    enclosureType: 'audio/mpeg',
    duration: 2400,
    position: 1200,
  }),
  article(7, 'I corvi ricordano i volti per anni, e lo insegnano ai piccoli', 'Quanta Magazine', 8, 'read', 100),
]

const kept: Kept[] = [
  {
    id: 9,
    itemId: 4,
    url: 'https://example.org/4',
    title: 'SQLite, vent’anni dopo: come si mantiene un file che usano tutti',
    source: 'Quanta Magazine',
    category: 'Tecnologia/Database',
    collections: ['Tecnologia/Database'],
    keptAt: ago(26),
    marks: [],
    markCount: 1,
    noteCount: 0,
  },
  {
    id: 10,
    url: 'https://example.org/10',
    title: 'Il porto si sveglia prima della città',
    source: 'costa.example',
    category: '',
    collections: [],
    keptAt: ago(200),
    marks: [],
    markCount: 0,
    noteCount: 0,
  },
]

const sources = ['Doppiozero', 'Il Post', 'Quanta Magazine'].map((name, i) => ({
  id: name,
  name,
  folder: i < 2 ? 'Cultura' : 'Scienza',
})) as Source[]

const deciding = (): Decide => ({
  selected: false,
  collections: ['Le cose semplici durano?'],
  onRead: nothing,
  onLater: nothing,
  onKeep: nothing,
  onSkip: nothing,
  onCollect: async () => true,
})
const page = (tab: Tab, items: Item[], q = '', pane: ReactNode = null, found: Kept[] = [], narrow: Narrow = {}) => (
  <div className="flex min-h-dvh bg-surface">
    <LibraryPage
      words={words}
      lang="it"
      now={NOW}
      tab={tab}
      library={{
        typed: q,
        setTyped: nothing,
        q,
        of: { show: q || tab === 'kept' ? 'all' : tab, q },
        narrow,
        items,
        kept: found,
        loaded: true,
        problem: '',
        hasMore: items.length > 3 && !q,
        more: async () => {},
        reload: async () => {},
        setItems: nothing,
      }}
      canAsk
      sources={sources}
      collections={['Le cose semplici durano?']}
      onNarrow={nothing}
      kept={pane}
      onTab={nothing}
      onOpen={nothing}
      onOpenKept={nothing}
      onAskMemory={nothing}
      onAdd={nothing}
      onWatch={nothing}
      onMute={nothing}
      onGalaxy={nothing}
      onTime={nothing}
      onMenu={nothing}
      decide={deciding}
    />
  </div>
)
const front = (all: boolean) => (
  <KeptFront
    words={words}
    lang="it"
    now={NOW}
    collections={all ? ['Europa', 'Le cose semplici durano?', 'Scienza', 'Tecnologia', 'Tecnologia/Database'] : []}
    marks={
      all
        ? [
            'Un solo file, nessun server, transazioni affidabili: la complessità che togli è quella che non devi più sorvegliare.',
            'Gli uccelli che non avevano mai visto la maschera la sgridavano comunque: l’avevano imparato.',
            'Un ponte dura se qualcuno lo guarda ogni anno.',
          ].map((quote, i) => ({ id: i, quote, at: 0, createdAt: ago(900), keptId: 9, title: some[i].title }))
        : []
    }
    kept={all ? kept : []}
    unplaced={all}
    onOpenKept={nothing}
    onShelf={nothing}
    onCollections={nothing}
    onCollection={nothing}
    onGoBackOver={nothing}
    onChanged={nothing}
  />
)

export const Recent: StoryObj = { name: 'Recenti', render: () => page('recent', some) }
export const Few: StoryObj = { name: 'Due articoli', render: () => page('recent', some.slice(0, 2)) }
export const Empty: StoryObj = { name: 'Vuota', render: () => page('recent', []) }
export const KeptPart: StoryObj = { name: 'Conservati', render: () => page('kept', [], '', front(true)) }
export const KeptEmpty: StoryObj = { name: 'Conservati, vuota', render: () => page('kept', [], '', front(false)) }
export const Search: StoryObj = {
  name: 'Una ricerca',
  render: () => page('recent', [some[3]], 'database', null, kept.slice(1)),
}
export const Narrowed: StoryObj = {
  name: 'Di una fonte, da un mese',
  render: () => page('read', [some[3], some[6]], '', null, [], { source: 'Quanta Magazine', month: '2026-03' }),
}
/** The months to go to: each in its place in the year, those with nothing left out. */
export const Months: StoryObj = {
  name: 'I mesi',
  beforeEach: () => {
    const was = api.months
    api.months = () =>
      Promise.resolve({
        months: ['2026-12', '2026-11', '2026-10', '2026-08', '2026-03', '2025-12', '2025-10'].map((month) => ({
          month,
          articles: 3,
        })),
      })
    return () => {
      api.months = was
    }
  },
  render: () => (
    <div className="min-h-dvh bg-surface p-4">
      <div className="w-72 rounded-card border border-default bg-pop px-4 py-3">
        <MonthPick words={words} lang="it" of={{ show: 'all' }} at="2026-08" onPick={nothing} />
      </div>
    </div>
  ),
}
export const NotFound: StoryObj = { name: 'Una ricerca senza esito', render: () => page('recent', [], 'maratona') }

/** An article in each of its states: said in words, and by the button that is on. */
export const Where: StoryObj = {
  name: 'Dov’è',
  render: () => (
    <main className="min-h-dvh bg-surface">
      <ul className="page">
        {(['new', 'later', 'started', 'read', 'skipped'] as const).map((s, i) => (
          <LibraryRow
            key={s}
            item={article(20 + i, `Articolo ${i + 1}`, 'Il Post', 4, s, 3)}
            words={words}
            lang="it"
            now={NOW}
            decide={deciding()}
            onOpen={nothing}
          />
        ))}
      </ul>
    </main>
  ),
}
