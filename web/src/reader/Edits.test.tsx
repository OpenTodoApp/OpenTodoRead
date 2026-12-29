import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { api, type Changes, type Item } from '../api'
import { en } from '../i18n/words'
import { Edits, editedSince } from './Edits'

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

const item = { id: 1, edited: '2026-12-20T10:00:00Z', touched: '2026-12-19T10:00:00Z', state: 'read' } as Item
const answer: Changes = {
  versions: [
    { id: 1, since: '2026-12-18T10:00:00Z', until: '2026-12-18T12:00:00Z' },
    { id: 2, since: '2026-12-18T12:00:00Z', until: '2026-12-20T10:00:00Z' },
  ],
  from: 1,
  paragraphs: [
    { parts: [{ text: 'Ten', change: 'removed' }, { text: 'Twelve', change: 'added' }, { text: ' people' }] },
  ],
}

function open(seen?: string) {
  const asked = vi.spyOn(api, 'changes').mockImplementation(async (_, from) => ({ ...answer, from: from ?? 1 }))
  const view = render(<Edits words={en} item={item} lang="en" seen={seen} />)
  const line = view.container.querySelector('details')!
  line.open = true
  fireEvent(line, new Event('toggle'))
  return asked
}

describe('what changed in an article', () => {
  it('is asked for once opened, and says what went and what came', async () => {
    const asked = open()
    await waitFor(() => expect(screen.getByText('Twelve').tagName).toBe('INS'))
    expect(screen.getByText('Ten').tagName).toBe('DEL')
    expect(asked).toHaveBeenCalledTimes(1)
    fireEvent.change(screen.getByLabelText(en.editedCompare), { target: { value: '2' } })
    await waitFor(() => expect(asked).toHaveBeenLastCalledWith(1, 2))
  })

  it('starts from what the person read', async () => {
    const asked = open('2026-12-19T10:00:00Z')
    await waitFor(() => expect(asked).toHaveBeenLastCalledWith(1, 2))
    await waitFor(() => expect(screen.getByLabelText<HTMLSelectElement>(en.editedCompare).value).toBe('2'))
    expect(screen.getByText(en.editedSinceRead)).toBeTruthy()
  })

  it('is nothing for an article never edited', () => {
    const { container } = render(<Edits words={en} item={{ ...item, edited: undefined }} lang="en" />)
    expect(container.innerHTML).toBe('')
  })

  it('is marked in a list only when it changed after the person was at it', () => {
    expect(editedSince(item)).toBe(true)
    expect(editedSince({ ...item, touched: '2026-12-21T10:00:00Z' })).toBe(false)
    expect(editedSince({ ...item, touched: undefined, state: 'new' })).toBe(false)
  })
})
