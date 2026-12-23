import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { api, Refusal, type Item, type SoundWork } from '../api'
import { en } from '../i18n/words'
import { WholeText } from './WholeText'
import { MakeSpeech, WriteSaid } from './SoundWork'

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  vi.useRealTimers()
})

const item = { id: 7, title: 'Seven' } as Item
const spoken = { by: 'tts', voice: 'alba', seconds: 600, marks: [{ place: 0, at: 0 }] }

describe('the sound of an article', () => {
  const article = (over: Partial<Item> = {}) => ({ ...item, content: '<p>One.</p>', ...over }) as Item
  const show = (it: Item) => {
    const onChange = vi.fn()
    const onRemove = vi.fn()
    const onListen = vi.fn()
    render(<MakeSpeech words={en} item={it} onListen={onListen} onChange={onChange} onRemove={onRemove} />)
    return { onChange, onRemove, onListen }
  }

  it('is made after saying how much text goes where, and then the article is read again', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    const takes = { characters: 9000, seconds: 600, by: 'tts', voice: 'alba', host: 'home' }
    vi.spyOn(api, 'speech')
      .mockResolvedValueOnce({ ...takes, state: 'none' })
      .mockResolvedValue({ state: 'made' })
    const make = vi.spyOn(api, 'makeSpeech').mockResolvedValue({ ...takes, state: 'making', done: 0 })
    const { onChange } = show(article())
    fireEvent.click(await screen.findByRole('button', { name: en.speechMake }))
    expect(screen.getByRole('status').textContent).toBe(en.speechAsk('9,000', 10, 'home'))
    expect(make).not.toHaveBeenCalled()
    press(en.speechStart)
    expect(await screen.findByText(en.speechMaking(0, 10))).toBeTruthy()
    await act(() => vi.advanceTimersByTimeAsync(4000))
    expect(onChange).toHaveBeenCalledTimes(1)
  })

  it('is not offered without a voice', async () => {
    const look = vi.spyOn(api, 'speech').mockResolvedValue({ state: 'none', characters: 9000, seconds: 600 })
    show(article())
    await act(async () => {})
    expect(look).toHaveBeenCalled()
    expect(screen.queryByRole('button')).toBeNull()
  })

  it('is heard from where it was made, and removed after asking', async () => {
    const remove = vi.spyOn(api, 'removeSpeech').mockResolvedValue(undefined)
    const { onChange, onRemove, onListen } = show(article({ spoken }))
    expect(screen.getByRole('status').textContent).toBe(en.speechReady)
    press(en.listen)
    expect(onListen).toHaveBeenCalledTimes(1)
    press(en.saidForget)
    expect(remove).not.toHaveBeenCalled()
    press(en.saidForget)
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled())
    expect(onRemove).toHaveBeenCalled()
  })
})

const none: SoundWork = { state: 'none', seconds: 3250, by: 'ear', host: 'speech.test' }

function page(first: SoundWork, ...then: SoundWork[]) {
  const left = [...then]
  const look = vi.spyOn(api, 'transcript').mockImplementation(async () => left.shift() ?? then.at(-1) ?? first)
  look.mockImplementationOnce(async () => first)
  const write = vi.spyOn(api, 'writeTranscript').mockResolvedValue({ ...none, state: 'writing', done: 0 })
  const stop = vi.spyOn(api, 'stopTranscript').mockResolvedValue(undefined)
  const onWritten = vi.fn()
  render(<WriteSaid words={en} item={item} onWritten={onWritten} />)
  return { write, stop, onWritten }
}
const press = (name: string) => fireEvent.click(screen.getByRole('button', { name }))

describe('writing what is said', () => {
  it('says how long it is and where the sound goes before anything is sent, then how far it got', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    const { write, onWritten } = page(none, { ...none, state: 'writing', done: 720 }, { state: 'written', by: 'ear' })
    fireEvent.click(await screen.findByRole('button', { name: en.writeSaid }))
    expect(screen.getByRole('status').textContent).toBe(en.writeAsk(54, 'speech.test'))
    expect(write).not.toHaveBeenCalled()
    press(en.writeStart)
    expect(await screen.findByText(en.writingSaid(0, 54))).toBeTruthy()
    await act(() => vi.advanceTimersByTimeAsync(4000))
    expect(screen.getByText(en.writingSaid(12, 54))).toBeTruthy()
    expect(onWritten).not.toHaveBeenCalled()
    await act(() => vi.advanceTimersByTimeAsync(4000))
    expect(onWritten).toHaveBeenCalledTimes(1)
  })

  it('leads to the settings without a model', async () => {
    const { write } = page({ state: 'none' })
    fireEvent.click(await screen.findByRole('button', { name: en.writeSaid }))
    expect(screen.getByText(en.writeNeeds)).toBeTruthy()
    press(en.writeChoose)
    expect(location.pathname).toBe('/settings/listening')
    expect(write).not.toHaveBeenCalled()
  })

  it('says why it stopped, and goes on', async () => {
    const { write } = page({ ...none, state: 'failed', done: 720, why: 'limit' })
    expect(await screen.findByText(`${en.writingStopped(12)} ${en.tryWhy('limit')}`)).toBeTruthy()
    press(en.writeGoOn)
    press(en.writeStart)
    expect(write).toHaveBeenCalledWith(7)
    await screen.findByText(en.writingSaid(0, 54))
  })

  it('leads to the settings when the key was refused', async () => {
    page({ ...none, state: 'failed', done: 0, why: 'key' })
    history.replaceState(null, '', '/')
    fireEvent.click(await screen.findByRole('button', { name: en.settings }))
    expect(location.pathname).toBe('/settings/listening')
  })

  it('is not taken away at the first press', () => {
    const onFeed = vi.fn()
    render(<WholeText words={en} item={{ ...item, page: 'said', saidBy: 'ear' }} onPage={vi.fn()} onFeed={onFeed} />)
    press(en.saidForget)
    expect(screen.getByRole('status').textContent).toBe(en.saidForgetAsk)
    press(en.cancel)
    expect(screen.getByRole('status').textContent).toBe(en.saidByModel('ear'))
    press(en.saidForget)
    expect(onFeed).not.toHaveBeenCalled()
    press(en.saidForget)
    expect(onFeed).toHaveBeenCalledTimes(1)
  })

  it('can be stopped, and says when another episode is being written', async () => {
    const { write, stop } = page({ ...none, state: 'writing', done: 60 }, { ...none, done: 60 })
    fireEvent.click(await screen.findByRole('button', { name: en.writeStop }))
    expect(stop).toHaveBeenCalledWith(7)
    fireEvent.click(await screen.findByRole('button', { name: en.writeGoOn }))
    write.mockRejectedValue(new Refusal(409, 'writing', 'Another episode is being written.'))
    press(en.writeStart)
    expect(await screen.findByText('Another episode is being written.')).toBeTruthy()
  })
})
