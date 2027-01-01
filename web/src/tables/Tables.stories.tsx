import type { Meta, StoryObj } from '@storybook/react-vite'
import type { ReactNode } from 'react'
import { it as words } from '../i18n/words'
import { PutOnTable } from './PutOnTable'
import { TablePage } from './TablePage'
import { TablesPage } from './TablesPage'
import { emptyTable, sampleTable, tablesServer } from './sample'

// The tables: free spaces where articles, highlights and notes are laid out, linked and made into a text.
const meta: Meta = { title: 'Tavoli/Tavolo', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const inside = (page: ReactNode) => <div className="flex h-dvh bg-canvas">{page}</div>
const table = (id = sampleTable.id) =>
  inside(
    <TablePage
      id={id}
      words={words}
      lang="it"
      onBack={nothing}
      onOpenItem={nothing}
      onOpenKept={nothing}
      onMenu={nothing}
      onOut={nothing}
    />,
  )
/** As one opens it with these answers from the server, and this view of before. */
const begin =
  (server = tablesServer(), look: object = {}) =>
  () => {
    const real = window.fetch
    window.fetch = server as typeof fetch
    localStorage.setItem('table-look', JSON.stringify(look))
    return () => {
      window.fetch = real
      localStorage.removeItem('table-look')
    }
  }

export const Tavolo: StoryObj = { beforeEach: begin(), render: () => table() }
export const ComeTavolo: StoryObj = {
  name: 'Come tavolo, anche sul telefono',
  beforeEach: begin(undefined, { view: 'space' }),
  render: () => table(),
}
export const ConIlTesto: StoryObj = {
  name: 'Con il testo',
  beforeEach: begin(undefined, { view: 'text', text: true }),
  render: () => table(),
}
export const Vuoto: StoryObj = { beforeEach: begin(tablesServer(emptyTable)), render: () => table(emptyTable.id) }
export const NonCePiu: StoryObj = {
  name: 'Non c’è più',
  beforeEach: begin(async () => Response.json({ error: { code: 'not_found', message: '' } }, { status: 404 })),
  render: () => table(),
}

const list = () =>
  inside(
    <TablesPage
      words={words}
      lang="it"
      collections={['Casa/Riscaldamento', 'Città', 'Idee']}
      onTable={nothing}
      onMenu={nothing}
      onOut={nothing}
    />,
  )
export const Elenco: StoryObj = { beforeEach: begin(), render: list }

export const QualeTavolo: StoryObj = {
  name: 'Su quale tavolo',
  beforeEach: begin(),
  render: () => (
    <div>
      {list()}
      <PutOnTable laying={{ what: { items: [1] } }} words={words} onDone={nothing} onClose={nothing} />
    </div>
  ),
}
