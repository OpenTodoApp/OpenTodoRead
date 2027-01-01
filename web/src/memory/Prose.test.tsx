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

describe('the links inside a text', () => {
  it('go to their place in it, and leave the address of the app as it is', () => {
    const went: string[] = []
    Element.prototype.scrollIntoView = function (how) {
      went.push(`${this.id} ${(how as ScrollIntoViewOptions).block}`)
    }
    const { container } = render(
      <>
        <p id="in-2">Not in the text.</p>
        <Prose
          words={en}
          html={`<p>Tide<a id="in-1" href="#in-2">1</a> <a href="#in-9">gone</a></p><h2 id="in-2">A chapter <a href="#in-1">Back</a></h2>`}
          cite=""
        />
      </>,
    )
    const at = location.href
    // The click is the app's: fireEvent says false when its default was prevented.
    expect(fireEvent.click(screen.getByText('1'))).toBe(false)
    expect(document.activeElement).toBe(container.querySelectorAll('#in-2')[1])
    fireEvent.click(screen.getByText('Back'))
    expect(document.activeElement).toBe(screen.getByText('1'))
    expect(fireEvent.click(screen.getByText('gone'))).toBe(false)
    expect(went).toEqual(['in-2 start', 'in-1 center'])
    expect(location.href).toBe(at)
  })
})

describe('a note of the text', () => {
  const html =
    '<p>Said<sup><a href="#in-1" id="in-2">1</a></sup>.</p><ol><li id="in-1">Who said it. <a href="#in-2">↩</a></li></ol>'

  it('opens where its number is, goes to its place and comes back', () => {
    Element.prototype.scrollIntoView = vi.fn()
    render(<Prose words={en} html={html} cite="" />)
    const number = screen.getByRole('link', { name: '1' })
    fireEvent.click(number)
    expect(screen.getByRole('dialog', { name: en.theNote }).textContent).toContain('Who said it.')
    fireEvent.keyDown(document, { key: 'Escape' })
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(document.activeElement).toBe(number)
    fireEvent.click(number)
    fireEvent.click(screen.getByRole('button', { name: en.goToNote }))
    expect(screen.queryByRole('dialog')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: en.backToWords }))
    expect(screen.queryByRole('button', { name: en.backToWords })).toBeNull()
    expect(Element.prototype.scrollIntoView).toHaveBeenCalledTimes(2)
  })
})
