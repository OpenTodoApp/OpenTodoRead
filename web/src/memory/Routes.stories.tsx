import type { Meta, StoryObj } from '@storybook/react-vite'
import type { RoutePage, WayOn } from '../api'
import { it as words } from '../i18n/words'
import { ContinueView } from './ContinueRoute'
import { NewRoute, RouteView } from './RouteView'

// What a person carries in the memory: the design the maintainer chose (A of three, 2026-12-21). A title is
// a question or a subject.
const meta: Meta = { title: 'Memory/Rotte', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const at = (month: number, year = 2026) => new Date(Date.UTC(year, month - 1, 15, 12)).toISOString()

const page: RoutePage = {
  route: {
    id: 1,
    title: 'Le cose semplici durano di più?',
    answer: 'Dura ciò che è facile da riparare, non ciò che ha meno parti.',
    articles: 4,
    createdAt: at(3, 2025),
    changedAt: at(10),
  },
  steps: [
    {
      id: 1,
      kept: {
        id: 1,
        title: 'Perché SQLite basta per la maggior parte delle app',
        source: 'Field Notes',
        category: 'Tecnologia/Database',
        quote: 'La complessità che togli è quella che non devi più sorvegliare.',
      },
      text: '',
      at: at(3, 2025),
    },
    { id: 2, text: 'Sì: meno parti, meno guasti.', at: at(3, 2025) },
    {
      id: 3,
      kept: {
        id: 2,
        title: 'I ponti romani che portano ancora i camion',
        source: 'Pietre',
        category: 'Storia',
        quote: 'Nessuno li progettò per durare duemila anni. Non avevano pezzi che si potessero rompere.',
      },
      bond: 'supports',
      text: 'Stessa idea, senza computer: dura chi non ha giunti.',
      at: at(11, 2025),
    },
    {
      id: 4,
      kept: {
        id: 3,
        title: 'Quando il monolite non basta più',
        source: 'Changelog',
        category: 'Tecnologia',
        quote: 'Per quattro anni la semplicità ci ha fatto correre. Il quinto è stata il muro.',
      },
      bond: 'contradicts',
      text: 'Semplice da avviare non vuol dire semplice da far crescere.',
      addedBy: 'ai',
      at: at(6),
    },
    { id: 5, text: 'Sì, ma solo finché la cosa non cresce.', at: at(6) },
    {
      id: 6,
      kept: {
        id: 4,
        title: 'Le foreste miste resistono meglio al caldo',
        source: 'Radici',
        category: 'Scienza',
        quote: 'Dove una specie cede, un’altra tiene. Quello che sembrava disordine era la riserva.',
      },
      bond: 'contradicts',
      text: 'Qui dura proprio ciò che ha più parti, perché si ripara da solo.',
      at: at(10),
    },
    { id: 7, text: 'Dura ciò che è facile da riparare, non ciò che ha meno parti.', at: at(10) },
  ],
  next: [
    ['Il motore del 1962 che i meccanici non vogliono cambiare', 'Officina'],
    ['Perché le città medievali si riparano meglio', 'Pietre'],
  ].map(([title, source], i): WayOn => ({
    kind: i ? 'side' : 'near',
    kept: {
      id: 10 + i,
      url: '',
      title,
      source,
      published: at(9),
      category: '',
      keptAt: at(9),
      marks: [],
      markCount: 0,
      noteCount: 0,
    },
  })),
}

const subject: RoutePage = {
  route: { id: 2, title: 'Cucina francese', articles: 1, createdAt: at(11), changedAt: at(12) },
  steps: [
    {
      id: 8,
      kept: {
        id: 5,
        title: 'Il burro bianco, spiegato da chi lo sbaglia',
        source: 'Tegami',
        category: 'Cucina',
        quote: 'La salsa non impazzisce per il calore, ma per la fretta.',
      },
      text: '',
      at: at(12),
    },
  ],
  next: [],
}

const view = (p: RoutePage) => (
  <div className="min-h-dvh bg-surface">
    <RouteView
      words={words}
      lang="it"
      page={p}
      onBack={nothing}
      onReword={nothing}
      onRemove={nothing}
      onThink={nothing}
      onAdd={nothing}
      onChangeStep={nothing}
      onRemoveStep={nothing}
      onOpenKept={nothing}
    />
  </div>
)

export const AQuestion: StoryObj = { name: 'Una domanda', render: () => view(page) }
export const ASubject: StoryObj = { name: 'Un tema', render: () => view(subject) }
export const New: StoryObj = {
  name: 'Nuova',
  render: () => (
    <div className="min-h-dvh bg-surface">
      <NewRoute words={words} onOpen={nothing} onBack={nothing} />
    </div>
  ),
}
export const Continue: StoryObj = {
  name: 'Continua',
  render: () => (
    <div className="min-h-dvh bg-surface">
      <ContinueView
        words={words}
        routes={[
          { ...page.route, in: false },
          { ...subject.route, in: false },
        ]}
        onAdd={nothing}
        onClose={nothing}
      />
    </div>
  ),
}
