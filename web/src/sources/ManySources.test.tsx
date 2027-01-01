import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import { en as words } from '../i18n/words'
import { AddSource } from './AddSource'
import { found, listed, starters } from './fixtures'

const asked: [string, unknown][] = []
let answer: (path: string) => Response

beforeEach(() => {
  asked.length = 0
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true
  }
  vi.stubGlobal('fetch', (path: string, init?: RequestInit) => {
    asked.push([path, init?.body ? JSON.parse(init.body as string) : undefined])
    return Promise.resolve(answer(path))
  })
})
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const json = (body: object, status = 200) => new Response(JSON.stringify(body), { status })
const lines = (...all: object[]) => new Response(all.map((l) => JSON.stringify(l) + '\n').join(''))
const show = (more: object = {}) => {
  const onManyFollowed = vi.fn()
  const onSubject = vi.fn()
  render(
    <AddSource
      words={words}
      folders={['Sea']}
      subjects={starters}
      onSubject={onSubject}
      onClose={() => {}}
      onAdded={() => {}}
      onManyFollowed={onManyFollowed}
      {...more}
    />,
  )
  return { onManyFollowed, onSubject }
}

test('a pasted list is looked at, and what stays ticked is followed together', async () => {
  answer = (path) =>
    path.endsWith('/look')
      ? lines({ total: found.length, left: 0 }, ...found.map((source) => ({ source })), { done: true })
      : json({ added: 3, skipped: 0, full: false })
  const { onManyFollowed } = show()
  const text = 'https://a.test\nhttps://b.test'
  fireEvent.paste(screen.getByLabelText(words.several.field), { clipboardData: { getData: () => text } })
  expect(await screen.findByText(words.several.found(4))).toBeTruthy()
  expect(asked[0]).toEqual(['/api/v1/sources/look', { text }])
  expect(screen.getByText(words.several.closedShort('Instagram'))).toBeTruthy()
  expect(screen.getByRole<HTMLInputElement>('checkbox', { name: /Sterna/ }).disabled).toBe(true)
  fireEvent.click(screen.getByRole('checkbox', { name: /Il molo/ }))
  fireEvent.click(screen.getByRole('button', { name: words.followN(3) }))
  await waitFor(() => expect(onManyFollowed).toHaveBeenCalledWith(3, ''))
  const sent = (asked[1]![1] as { sources: { title: string; folder?: string }[] }).sources
  expect(sent.map((s) => [s.title, s.folder])).toEqual([
    ['Quaderni di bordo', 'Mare'],
    ['Fari e lanterne', ''],
    ['Maree', ''],
  ])
})

test('the file of another reader comes in its folders, and a whole folder can be left out', () => {
  show({ many: { rows: listed, total: listed.length, listed: true } })
  expect(screen.getByRole('button', { name: words.followN(9) })).toBeTruthy()
  fireEvent.click(screen.getByRole('checkbox', { name: /^Mare\s*4/ }))
  expect(screen.getByRole('button', { name: words.followN(5) })).toBeTruthy()
})

test('a subject opens its selection, a few ticked, in a folder with its name', async () => {
  answer = () => json({ added: 5, skipped: 0, full: false })
  const { onManyFollowed } = show()
  fireEvent.click(screen.getByRole('button', { name: 'Scienza' }))
  fireEvent.click(screen.getByRole('button', { name: words.followN(5) }))
  await waitFor(() => expect(onManyFollowed).toHaveBeenCalledWith(5, 'Scienza'))
  const sent = (asked[0]![1] as { sources: { folder: string }[] }).sources
  expect(sent.every((s) => s.folder === 'Scienza')).toBe(true)
})

test('a closed network is named, and its name can be looked for on the web', async () => {
  answer = () => json({ error: { code: 'closed_site', message: '', network: 'Instagram' } }, 422)
  const { onSubject } = show()
  fireEvent.change(screen.getByLabelText(words.several.field), { target: { value: 'instagram.com/sea_gull' } })
  fireEvent.click(screen.getByRole('button', { name: words.look }))
  expect(await screen.findByText(words.several.closed('Instagram'))).toBeTruthy()
  fireEvent.click(screen.getByRole('button', { name: words.several.closedFind('sea gull') }))
  expect(onSubject).toHaveBeenCalledWith('sea gull')
})
