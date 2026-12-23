import { act, cleanup, render } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { api, type Item } from '../api'
import { usePlace } from './usePlace'

const html = '<div><p>One 😀 one.</p><ul><li>Two</li><li>Three</li></ul></div><p>Four</p><p>Five</p>'

function Page({ item }: { item: Item }) {
  const box = usePlace(item)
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

  it('is told when the person leaves for another article', () => {
    const tell = vi.spyOn(api, 'setPlace').mockResolvedValue()
    const { rerender } = render(<Page item={item()} />)
    scroll(900, 400)
    expect(tell).not.toHaveBeenCalled()
    rerender(<Page item={item({ id: 2 })} />)
    expect(tell.mock.calls).toEqual([[1, 15]])
  })
})
