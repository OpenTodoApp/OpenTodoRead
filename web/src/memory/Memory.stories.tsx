import type { Meta, StoryObj } from '@storybook/react-vite'
import type { Category, Kept } from '../api'
import { it as words } from '../i18n/words'
import { NOW } from '../proposals/api-fixtures'
import { KeptView } from './KeptView'
import { CategoryTree, KeptRow } from './MemoryList'

// The memory as "Biblioteca", the design the maintainer chose (Proposals/memory, A), piece by piece.
const meta: Meta = { title: 'Memory/Biblioteca', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const ago = (h: number) => new Date(NOW - h * 3_600_000).toISOString()

const categories: Category[] = [
  { path: 'Europa', n: 26 },
  { path: 'Scienza', n: 31 },
  { path: 'Scienza/Animali', n: 9 },
  { path: 'Scienza/Spazio', n: 22 },
  { path: 'Tecnologia', n: 48 },
  { path: 'Tecnologia/Database', n: 21 },
  { path: 'Tecnologia/Go', n: 17 },
]

const kept: Kept[] = [
  {
    id: 1,
    url: 'https://example.org/sqlite',
    title: 'Perché SQLite basta per la maggior parte delle app',
    source: 'Field Notes',
    published: ago(30),
    category: 'Tecnologia/Database',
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
        <CategoryTree
          words={words}
          categories={categories}
          unplaced={14}
          total={119}
          category="Tecnologia"
          onCategory={nothing}
        />
      </nav>
      <ul className="flex max-w-[44rem] flex-1 flex-col gap-1 px-2 pt-4">
        {kept.map((k, i) => (
          <KeptRow key={k.id} words={words} kept={k} lang="it" now={NOW} active={i === 0} onOpen={nothing} />
        ))}
      </ul>
    </div>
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
        categories={categories}
        onBack={nothing}
        onPlace={nothing}
        onNote={nothing}
        onForget={nothing}
        onMark={nothing}
        onMarkNote={nothing}
        onUnmark={nothing}
      />
    </article>
  ),
}
