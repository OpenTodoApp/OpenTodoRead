import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { Refusal, type PassageAsk } from '../api'
import { en } from '../i18n/words'
import { Prose } from './Prose'

afterEach(() => {
  window.getSelection()?.removeAllRanges()
  cleanup()
})

/** Selects the first paragraph, as a person would. */
function select(root: HTMLElement) {
  // jsdom lays nothing out.
  Range.prototype.getBoundingClientRect = () => new DOMRect()
  window.getSelection()!.selectAllChildren(root.querySelector('p')!)
  fireEvent(document, new Event('selectionchange'))
}

describe('the bar of a selection', () => {
  it('asks the AI about the words, and keeps the answer as a note', async () => {
    const asked: PassageAsk[] = []
    const onAsk = vi.fn((a: PassageAsk) => {
      asked.push(a)
      return asked.length === 1
        ? Promise.reject(new Refusal(429, 'ai_limit', 'Wait a moment.'))
        : Promise.resolve('A quay.')
    })
    const onMark = vi.fn()
    const { container } = render(
      <Prose words={en} html="<p>The crates are on the quay.</p>" cite="" onMark={onMark} onAsk={onAsk} />,
    )
    select(container)
    fireEvent.click(await screen.findByRole('button', { name: en.askSelection }))
    fireEvent.click(screen.getByRole('button', { name: en.explain }))
    expect(await screen.findByText('Wait a moment.')).toBeTruthy()
    // Writing the question takes the selection away, not the panel.
    window.getSelection()!.removeAllRanges()
    fireEvent(document, new Event('selectionchange'))
    fireEvent.change(screen.getByLabelText(en.askWords), { target: { value: 'What is it?' } })
    fireEvent.click(screen.getByRole('button', { name: en.ask }))
    await screen.findByText('A quay.')
    const quote = 'The crates are on the quay.'
    expect(asked).toEqual([
      { quote, do: 'explain' },
      { quote, do: 'ask', question: 'What is it?' },
    ])
    fireEvent.click(screen.getByRole('button', { name: en.keepAsNote }))
    expect(onMark).toHaveBeenCalledWith(quote, 0, 'A quay.')
    await waitFor(() => expect(screen.queryByRole('toolbar')).toBeNull())
  })

  it('does not speak of an AI that is not there', async () => {
    const { container } = render(<Prose words={en} html="<p>Words.</p>" cite="" onMark={() => {}} />)
    select(container)
    expect(await screen.findByRole('button', { name: en.copyQuote })).toBeTruthy()
    expect(screen.queryByRole('button', { name: en.askSelection })).toBeNull()
  })
})
