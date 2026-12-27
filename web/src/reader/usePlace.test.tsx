import { act, cleanup, render } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { api, type Item } from '../api'
import { secondIn, usePlace } from './usePlace'

const html = '<div><p>One 😀 one.</p><ul><li>Two</li><li>Three</li></ul></div><p>Four</p><p>Five</p>'

function Page({ item, onEnd }: { item: Item; onEnd?: () => void }) {
  const box = usePlace(item, false, undefined, onEnd)
  return (
    <div ref={box}>
      <div className="article" dangerouslySetInnerHTML={{ __html: item.content ?? '' }} />
    </div>
  )
}

// Every paragraph is 400 px high, in a window of 768.
let scrolled = 0
const went: string[] = []
const names = ['One 😀 one.', 'Two', 'Three', 'Four', 'Five']
beforeEach(() => {
  vi.useFakeTimers()
  localStorage.clear()
  scrolled = 0
  went.length = 0
  vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (this: Element) {
    const n = names.indexOf(this.textContent ?? '')
    const top = (n < 0 ? 100 : 100 + n * 400) - scrolled
    return { top, bottom: top + (n < 0 ? 2000 : 400) } as DOMRect
  })
  Element.prototype.scrollIntoView = function (this: Element) {
    went.push(this.textContent ?? '')
  }
})
afterEach(() => {
  cleanup()
  vi.useRealTimers()
  vi.restoreAllMocks()
})

const scroll = (to: number, wait = 5000) =>
  act(() => {
    scrolled = to
    document.dispatchEvent(new Event('scroll'))
    vi.advanceTimersByTime(wait)
  })
const item = (over: Partial<Item> = {}) => ({ id: 1, content: html, ...over }) as Item

describe('the place in an episode whose text has times', () => {
  const said =
    '<p>Notes</p><p data-at="0">One</p><p data-at="60">Two</p><p data-at="120">Three</p><p data-at="180">Four</p><p data-at="240">Five</p>'
  const all = ['Notes', 'One', 'Two', 'Three', 'Four', 'Five']
  const onRead = vi.fn()
  function Episode({ at = 0, ...over }: { at?: number } & Partial<Item>) {
    const it = item({ page: 'said', content: said, ...over })
    const box = usePlace(it, false, { at, onRead })
    return (
      <div ref={box} data-testid="box">
        <div className="article" dangerouslySetInnerHTML={{ __html: it.content ?? '' }} />
      </div>
    )
  }
  beforeEach(() => {
    onRead.mockClear()
    vi.mocked(Element.prototype.getBoundingClientRect).mockImplementation(function (this: Element) {
      const n = all.indexOf(this.textContent ?? '')
      const top = (n < 0 ? 100 : 100 + n * 700) - scrolled
      return { top, bottom: top + (n < 0 ? 4200 : 700) } as DOMRect
    })
  })

  it('opens where they stopped listening', () => {
    render(<Episode at={130} />)
    expect(went).toEqual(['Three'])
  })

  it('moves where they listen as they read on, and to the end', () => {
    const tell = vi.spyOn(api, 'setPlace').mockResolvedValue()
    render(<Episode />)
    scroll(800) // the notes have gone by: not known yet whether they read or look
    expect(tell).not.toHaveBeenCalled()
    scroll(1500)
    expect(onRead).toHaveBeenLastCalledWith(60, false)
    expect(tell).toHaveBeenLastCalledWith(1, 9)
    scroll(2300)
    scroll(3000)
    scroll(3600)
    expect(onRead).toHaveBeenLastCalledWith(0, true)
  })

  it('is not lost by looking for something, before or far ahead', () => {
    const tell = vi.spyOn(api, 'setPlace').mockResolvedValue()
    render(<Episode at={130} />)
    scroll(2300)
    scroll(900)
    scroll(1500)
    scroll(3500)
    expect(tell).not.toHaveBeenCalled()
  })

  it('is heard from the paragraph they are at', () => {
    const { getByTestId } = render(<Episode at={70} />)
    expect(secondIn(getByTestId('box'), 70)).toBeUndefined()
    scrolled = 2300
    expect(secondIn(getByTestId('box'), 70)).toBe(120)
    scrolled = 1600
    expect(secondIn(getByTestId('box'), 70)).toBeUndefined() // it goes on from the second, not from the paragraph
  })
})

describe('the place in an article', () => {
  it('is told once the person is still, and only when it changes', () => {
    const tell = vi.spyOn(api, 'setPlace').mockResolvedValue()
    render(<Page item={item()} />)
    scroll(10)
    expect(tell).not.toHaveBeenCalled()
    scroll(900)
    scroll(950)
    expect(tell.mock.calls).toEqual([[1, 15]]) // "One 😀 one. Two " and then Three
    scroll(0)
    expect(tell).toHaveBeenLastCalledWith(1, 0)
  })

  it('goes back there when the text comes, and says nothing of it', () => {
    const tell = vi.spyOn(api, 'setPlace').mockResolvedValue()
    const { rerender } = render(<Page item={item({ content: undefined })} />)
    expect(went).toEqual([])
    rerender(<Page item={item({ place: 15 })} />)
    expect(went).toEqual(['Three'])
    scroll(900)
    rerender(<Page item={item({ place: 15, read: true })} />)
    expect(went).toEqual(['Three'])
    expect(tell).not.toHaveBeenCalled()
  })

  it('leaves who has already moved where they are', () => {
    scrolled = 300
    render(<Page item={item({ place: 15 })} />)
    expect(went).toEqual([])
  })

  it('starts over once the end was in view', () => {
    const tell = vi.spyOn(api, 'setPlace').mockResolvedValue()
    render(<Page item={item({ place: 15 })} />)
    scroll(1400)
    expect(tell.mock.calls).toEqual([[1, 0]])
  })

  it('says when the end came into view, and not before', () => {
    vi.spyOn(api, 'setPlace').mockResolvedValue()
    const end = vi.fn()
    render(<Page item={item()} onEnd={end} />)
    scroll(900)
    expect(end).not.toHaveBeenCalled()
    scroll(1400)
    expect(end).toHaveBeenCalledOnce()
  })

  it('is told when the person leaves for another article', () => {
    const tell = vi.spyOn(api, 'setPlace').mockResolvedValue()
    const { rerender } = render(<Page item={item()} />)
    scroll(900, 400)
    expect(tell).not.toHaveBeenCalled()
    rerender(<Page item={item({ id: 2 })} />)
    expect(tell.mock.calls).toEqual([[1, 15]])
  })

  it('is not at the end for being brought back near it: only for scrolling there', () => {
    const onEnd = vi.fn()
    Element.prototype.scrollIntoView = () => (scrolled = 1400) as never
    render(<Page item={item({ place: 16 })} onEnd={onEnd} />)
    scroll(1400)
    expect(onEnd).not.toHaveBeenCalled()
    scroll(1410)
    expect(onEnd).toHaveBeenCalled()
  })
})
