import type { Meta, StoryObj } from '@storybook/react-vite'
import type { LabelCount, LabelCover, Loose, Tidy } from '../api'
import { it as words } from '../i18n/words'
import type { ListAct } from '../reader/ListMenu'
import { CollectionsPage } from './CollectionsPage'
import { TidyView } from './TidyPage'
import { EditCollection, JoinCollection, MoveCollection, RemoveCollection } from './EditCollection'

// The collections shaped by the person: their page, and the dialogs that change one.
const meta: Meta = { title: 'Collections/Raccolte', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const saved = async () => {}

const labels: LabelCount[] = [
  { label: 'Da usare a lezione', unread: 2, shared: true },
  { label: 'Tecnologia', unread: 0, hue: 'violet' },
  { label: 'Tecnologia/Database', unread: 1 },
  { label: 'Tecnologia/Reti', unread: 0 },
  { label: 'Europa', unread: 0 },
  { label: 'Cucina', unread: 0, hue: 'orange' },
  { label: 'Vento e correnti', unread: 1, temporary: true },
]

/** A picture drawn here, so that the story asks nothing of the network. */
const drawn = (sky: string, land: string) =>
  `data:image/svg+xml,${encodeURIComponent(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 300" preserveAspectRatio="xMidYMid slice"><rect width="400" height="300" fill="${sky}"/><path d="M0 210 120 120 210 190 300 90 400 180V300H0Z" fill="${land}"/></svg>`)}`

const covers: Record<string, LabelCover> = {
  'Da usare a lezione': {
    pictures: [drawn('wheat', 'sienna'), drawn('lightblue', 'steelblue'), drawn('thistle', 'rebeccapurple')],
    titles: ['Perché i ponti romani sono ancora in piedi'],
    holds: 31,
  },
  Tecnologia: {
    pictures: [],
    titles: [
      'SQLite, vent’anni dopo: come si mantiene un file che usano tutti',
      'La rete che non si vede',
      'Una settimana senza notifiche',
    ],
    holds: 12,
  },
  Europa: { pictures: [drawn('honeydew', 'seagreen'), drawn('khaki', 'olive')], titles: [], holds: 4 },
  Cucina: { pictures: [], titles: [], holds: 0 },
  'Vento e correnti': { pictures: [], titles: ['Il faro di Capo Sant’Elia'], holds: 1 },
}

const acts = (): ListAct[] => [
  { icon: 'pencil', label: words.shape.edit, run: nothing },
  { icon: 'plus', label: words.shape.newIn, run: nothing },
  { icon: 'layers', label: words.shape.join, run: nothing },
  { icon: 'trash-2', label: words.shape.remove, run: nothing, apart: true },
]

const page = (list: LabelCount[]) => (
  <div className="flex min-h-dvh bg-surface">
    <CollectionsPage
      words={words}
      labels={list}
      covers={covers}
      acts={acts}
      onOpen={nothing}
      onNew={nothing}
      onTidy={nothing}
      onOrder={nothing}
      onNest={nothing}
      onMenu={nothing}
    />
  </div>
)

export const Page: StoryObj = { render: () => page(labels) }

export const None: StoryObj = { render: () => page([]) }

export const Edit: StoryObj = {
  render: () => <EditCollection words={words} labels={labels} at="Tecnologia" onSave={saved} onClose={nothing} />,
}

/** Going inside one that others read: it says so. */
export const IntoShared: StoryObj = {
  render: () => (
    <EditCollection
      words={words}
      labels={labels}
      at="Europa"
      inside="Da usare a lezione"
      onSave={saved}
      onClose={nothing}
    />
  ),
}

export const Join: StoryObj = {
  render: () => <JoinCollection words={words} labels={labels} at="Europa" onJoin={saved} onClose={nothing} />,
}

export const Move: StoryObj = {
  render: () => (
    <MoveCollection
      words={words}
      at="Europa"
      beside={['Da usare a lezione', 'Tecnologia', 'Europa', 'Cucina', 'Vento e correnti']}
      onMove={nothing}
      onClose={nothing}
    />
  ),
}

export const Remove: StoryObj = {
  render: () => <RemoveCollection words={words} labels={labels} at="Tecnologia" onYes={nothing} onClose={nothing} />,
}

const loose = (id: number, title: string, source: string): Loose => ({ id, title, source })
const untidy: Tidy = {
  groups: [
    {
      label: 'Tecnologia/Database',
      things: [
        loose(1, 'SQLite, vent’anni dopo: come si mantiene un file che usano tutti', 'Il Post'),
        loose(2, 'Perché abbiamo lasciato il cloud per un solo server', 'Lobsters'),
      ],
    },
    {
      label: 'Orto',
      new: true,
      things: [
        loose(3, 'Che cosa seminare a gennaio', 'Orto da coltivare'),
        loose(4, 'Il pomodoro che non ha bisogno di acqua', 'Internazionale'),
        loose(5, 'Una serra con i vetri delle vecchie finestre', 'Orto da coltivare'),
      ],
    },
    {
      label: '',
      new: true,
      things: [loose(6, 'Tre giorni a piedi sull’Appennino', 'Doppiozero'), loose(7, 'La via degli dèi', 'Il Post')],
    },
  ],
  rest: [loose(8, 'Il faro di Capo Sant’Elia', 'Altrove'), { kept: 9, title: 'Manuale della stampante', source: '' }],
}
const tidying = (tidy: Tidy) => (
  <div className="flex min-h-dvh bg-surface">
    <TidyView
      words={words}
      tidy={tidy}
      collections={labels.map((l) => l.label)}
      onFile={saved}
      onOpen={nothing}
      onBack={nothing}
      onMenu={nothing}
    />
  </div>
)

export const TidyUp: StoryObj = { name: 'Riordina', render: () => tidying(untidy) }

export const Tidied: StoryObj = { name: 'Riordina: tutto a posto', render: () => tidying({ groups: [], rest: [] }) }
