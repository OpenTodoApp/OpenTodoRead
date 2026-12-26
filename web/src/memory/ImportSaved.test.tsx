import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { api, Refusal } from '../api'
import { en } from '../i18n/words'
import { ImportSaved } from './ImportSaved'

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

it('asks only for the .csv when the .zip of a Reader library comes alone', async () => {
  const preview = vi.spyOn(api, 'importSaved').mockRejectedValueOnce(new Refusal(400, 'reader_list', ''))
  preview.mockRejectedValueOnce(new Refusal(400, 'not_saved_links', ''))
  preview.mockResolvedValueOnce({
    from: 'Readwise',
    found: 3,
    added: 3,
    withText: 3,
    skipped: 0,
    feed: 0,
    later: 2,
    waiting: 0,
    books: 0,
    booksAdded: 0,
    highlightsAdded: 0,
  })
  const zip = new File(['PK'], 'library.zip')
  const wrong = new File([''], 'other.csv')
  const list = new File(['URL'], 'library.csv')
  render(<ImportSaved words={en} files={[zip]} onImported={() => {}} onClose={() => {}} />)
  expect(await screen.findByText(en.importNoList)).toBeTruthy()
  fireEvent.change(screen.getByLabelText(en.importChooseList), { target: { files: [wrong] } })
  expect(await screen.findByText(en.importNotTheirs)).toBeTruthy()
  fireEvent.change(screen.getByLabelText(en.importChooseList), { target: { files: [list] } })
  expect(await screen.findByText(en.importLater(2))).toBeTruthy()
  expect(preview.mock.calls.map(([files]) => files)).toEqual([[zip], [zip, wrong], [zip, list]])
  expect(screen.getByRole('button', { name: en.importDo })).toBeTruthy()
})
