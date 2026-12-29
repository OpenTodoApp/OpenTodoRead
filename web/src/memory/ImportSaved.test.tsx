import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { api, Refusal } from '../api'
import { en } from '../i18n/words'
import { ImportSaved } from './ImportSaved'
import { Sending } from './sending'

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  vi.useRealTimers()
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
  const part = vi.spyOn(api, 'importPart')
  for (const upload of ['zip', 'wrong', 'list']) part.mockResolvedValueOnce({ upload, size: 9 })
  const zip = new File(['PK'], 'library.zip')
  const wrong = new File([''], 'other.csv')
  const list = new File(['URL'], 'library.csv')
  render(<ImportSaved words={en} files={[zip]} onImported={() => {}} onClose={() => {}} />)
  expect(await screen.findByText(en.importNoList)).toBeTruthy()
  fireEvent.change(screen.getByLabelText(en.importChooseList), { target: { files: [wrong] } })
  expect(await screen.findByText(en.importNotTheirs)).toBeTruthy()
  fireEvent.change(screen.getByLabelText(en.importChooseList), { target: { files: [list] } })
  expect(await screen.findByText(en.importLater(2))).toBeTruthy()
  expect(preview.mock.calls.map(([files]) => files)).toEqual([['zip'], ['zip', 'wrong'], ['zip', 'list']])
  expect(screen.getByRole('button', { name: en.importDo })).toBeTruthy()
})

const MB = 1024 * 1024
const pocket = {
  from: 'Pocket',
  found: 3,
  added: 3,
  withText: 3,
  skipped: 0,
  feed: 0,
  later: 0,
  waiting: 0,
  books: 0,
  booksAdded: 0,
  highlightsAdded: 0,
}

/** A server that keeps what it is sent, behind a proxy that takes parts of this size at most. */
function behindProxy(most: number) {
  const took: number[] = []
  let size = 0
  vi.spyOn(api, 'importPart').mockImplementation((part, _upload, at) => {
    if (part.size > most) return Promise.reject(new Refusal(413, 'internal', ''))
    expect(at).toBe(size)
    size += part.size
    took.push(part.size)
    return Promise.resolve({ upload: 'a', size })
  })
  return took
}

it('sends a large file in parts, smaller where the proxy takes less', async () => {
  const took = behindProxy(MB)
  const heard: number[] = []
  const file = new Blob([new Uint8Array(10 * MB)])
  const sending = new Sending()
  const send = () => sending.send([file], new AbortController().signal, (n) => heard.push(n))
  expect(await send()).toEqual(['a'])
  expect(took).toEqual(Array(10).fill(MB))
  expect(heard[0]).toBe(0)
  expect(heard.at(-1)).toBe(1)
  await send() // it is there already
  expect(took).toHaveLength(10)
})

it('goes on from where it was when a part is lost, and stops in the end', async () => {
  vi.useFakeTimers()
  const at: number[] = []
  const part = vi.spyOn(api, 'importPart').mockImplementation((p, _upload, from) => {
    at.push(from)
    return at.length === 2
      ? Promise.reject(new Refusal(0, 'offline', ''))
      : Promise.resolve({ upload: 'a', size: from + p.size })
  })
  const file = new Blob([new Uint8Array(12 * MB)])
  const sent = new Sending().send([file], new AbortController().signal, () => {})
  await vi.runAllTimersAsync()
  expect(await sent).toEqual(['a'])
  expect(at).toEqual([0, 8 * MB, 8 * MB])

  part.mockReset().mockRejectedValue(new Refusal(0, 'offline', ''))
  const never = expect(new Sending().send([file], new AbortController().signal, () => {})).rejects.toThrow()
  await vi.runAllTimersAsync()
  await never
  expect(part).toHaveBeenCalledTimes(6)
})

it('says that a proxy refused the file, not that the server is away', async () => {
  behindProxy(-1)
  render(<ImportSaved words={en} files={[new File(['PK'], 'a.zip')]} onImported={() => {}} onClose={() => {}} />)
  expect(await screen.findByText(en.proxyLarge)).toBeTruthy()
})

it('shows how much of a large file has gone', async () => {
  vi.spyOn(api, 'importPart')
    .mockResolvedValueOnce({ upload: 'a', size: 8 * MB })
    .mockReturnValueOnce(new Promise(() => {}))
  const file = new File([new Uint8Array(16 * MB)], 'a.zip')
  render(<ImportSaved words={en} files={[file]} onImported={() => {}} onClose={() => {}} />)
  await vi.waitFor(() => expect(screen.getByRole('progressbar').getAttribute('aria-valuenow')).toBe('50'))
  expect(screen.getByText(en.importSending)).toBeTruthy()
})

it('sends the file again when the server has dropped it', async () => {
  const part = vi.spyOn(api, 'importPart').mockResolvedValue({ upload: 'a', size: 9 })
  const saved = vi.spyOn(api, 'importSaved').mockResolvedValueOnce(pocket)
  saved.mockRejectedValueOnce(new Refusal(404, 'upload_gone', 'gone')).mockResolvedValueOnce(pocket)
  const done = vi.fn()
  render(<ImportSaved words={en} files={[new File(['PK'], 'a.zip')]} onImported={done} onClose={() => {}} />)
  fireEvent.click(await screen.findByRole('button', { name: en.importDo }))
  await vi.waitFor(() => expect(done).toHaveBeenCalledWith(pocket))
  expect(part).toHaveBeenCalledTimes(2)
})
