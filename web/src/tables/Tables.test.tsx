import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { en as words } from '../i18n/words'
import { PutOnTable } from './PutOnTable'
import { emptyTable, sampleTable, tablesServer } from './sample'
import { TablePage } from './TablePage'
import { TablesPage } from './TablesPage'

const w = words.tables
type Call = { url: string; method: string; body: string }
let calls: Call[]
function serve(table = sampleTable, other?: (url: string, method: string) => Response | undefined) {
  const answer = tablesServer(table, (url, init) => other?.(url, init?.method ?? 'GET'))
  vi.stubGlobal('fetch', (url: string, init?: RequestInit) => {
    calls.push({ url, method: init?.method ?? 'GET', body: String(init?.body ?? '') })
    return answer(url, init)
  })
}
const screenIs = (wide: boolean) =>
  vi.stubGlobal('matchMedia', () => ({ matches: wide, addEventListener() {}, removeEventListener() {} }))

beforeEach(() => {
  calls = []
  localStorage.clear()
  Element.prototype.scrollIntoView = () => {}
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  )
})
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const nothing = () => {}
function open(onOpenItem: (id: number) => void = nothing) {
  render(
    <TablePage
      id="pompa"
      words={words}
      lang="en"
      onBack={nothing}
      onOpenItem={onOpenItem}
      onOpenKept={nothing}
      onMenu={nothing}
      onOut={nothing}
    />,
  )
}
const changesSent = () => calls.filter((c) => c.method === 'PATCH').map((c) => JSON.parse(c.body) as unknown)

it('is a space on a computer: a card is chosen with the keyboard, moved, taken off and put back', async () => {
  screenIs(true)
  serve()
  open()
  const note = await screen.findByRole('option', { name: /^Note: Prima il sottotetto/ })
  note.focus()
  fireEvent.keyDown(note, { key: ' ' })
  expect(note.getAttribute('aria-selected')).toBe('true')
  fireEvent.keyDown(note, { key: 'ArrowRight', shiftKey: true })
  fireEvent.keyDown(note, { key: 'Delete' })
  expect(screen.queryByRole('option', { name: /^Note: Prima il sottotetto/ })).toBeNull()
  fireEvent.click(screen.getByRole('button', { name: words.undo }))
  expect(screen.getByRole('option', { name: /^Note: Prima il sottotetto/ })).toBeTruthy()
  await waitFor(() => expect(JSON.stringify(changesSent())).toContain('"nota"'))
})

it('opens an article from its card', async () => {
  screenIs(true)
  serve()
  const opened = vi.fn()
  open(opened)
  const card = await screen.findByRole('option', { name: /Isola il sottotetto/ })
  card.focus()
  fireEvent.keyDown(card, { key: 'Enter' })
  expect(opened).toHaveBeenCalledWith(5)
})

it('is a list on a phone, with the links said, and two cards are linked by touching them', async () => {
  screenIs(false)
  serve()
  open()
  const list = await screen.findByRole('group', { name: w.space })
  expect(within(list).getAllByText('quindi').length).toBeGreaterThan(0)
  fireEvent.click(within(list).getByText('Il Comune paga una parte del nuovo riscaldamento'))
  fireEvent.click(screen.getByRole('button', { name: w.tie }))
  expect(screen.getByText(w.tieTo('Il Comune paga una parte del nuovo riscald…'))).toBeTruthy()
  fireEvent.click(within(list).getByText('E il rumore al confine, di notte?'))
  await waitFor(() => expect(changesSent()).toEqual([{ links: [{ from: 'comune', to: 'rumore' }] }]))
})

it('offers what the person has when it is empty, on a phone too', async () => {
  screenIs(false)
  serve(emptyTable, (url, method) =>
    method === 'POST' && url.endsWith('/cards')
      ? Response.json({ cards: [sampleTable.cards[1]], there: 0, groups: [['comune']] })
      : undefined,
  )
  open()
  expect(await screen.findByText(w.yours)).toBeTruthy()
  fireEvent.click(await screen.findByRole('button', { name: /^Il Comune paga/ }))
  await waitFor(() => expect(calls.find((c) => c.method === 'POST')?.body).toContain('"items":[1]'))
  expect(await screen.findByRole('group', { name: w.space })).toBeTruthy()
})

it('has the text with its numbered sources', async () => {
  screenIs(true)
  localStorage.setItem('table-look', JSON.stringify({ text: true }))
  serve()
  open()
  expect(await screen.findByText(w.sources)).toBeTruthy()
  expect(screen.getByDisplayValue('Il resto lo decidono due numeri.')).toBeTruthy()
  const sources = screen.getByText(w.sources).closest('section, footer, div')!
  expect(within(sources as HTMLElement).getAllByRole('listitem')).toHaveLength(3)
})

it('says that a table is gone', async () => {
  screenIs(true)
  serve(sampleTable, () => Response.json({ error: { code: 'not_found', message: '' } }, { status: 404 }))
  open()
  expect(await screen.findByText(w.gone)).toBeTruthy()
})

it('lists the tables, one without a name by what is on it', async () => {
  serve()
  const onTable = vi.fn()
  render(<TablesPage words={words} lang="en" collections={[]} onTable={onTable} onMenu={nothing} onOut={nothing} />)
  fireEvent.click(await screen.findByRole('button', { name: /^I preventivi per una pompa/ }))
  expect(onTable).toHaveBeenCalledWith('due')
})

it('lays things on a table that is there, which can be taken back, or on a new one', async () => {
  const laid = {
    cards: [
      { ...sampleTable.cards[0], id: 'a' },
      { ...sampleTable.cards[1], id: 'b' },
    ],
    there: 1,
    groups: [],
  }
  serve(sampleTable, (_, method) =>
    method === 'POST' ? Response.json({ ...laid, id: 'nuovo', name: 'Casa' }) : undefined,
  )
  const onDone = vi.fn()
  render(
    <PutOnTable
      laying={{ what: { collection: 'Casa' }, name: 'Casa' }}
      words={words}
      onDone={onDone}
      onClose={nothing}
    />,
  )
  fireEvent.click(await screen.findByRole('button', { name: /Il rumore in città/ }))
  await waitFor(() => expect(onDone).toHaveBeenCalled())
  const [table, back] = onDone.mock.calls[0] as [{ id: string }, () => Promise<unknown>]
  expect(table.id).toBe('rumori')
  await back()
  expect(changesSent()).toEqual([{ cards: [{ id: 'b', off: true }] }])
})
