import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { en as words } from '../i18n/words'
import { Pages } from './Pages'
import { bring } from './places'

/** A window 1000 wide, two pages, that shows a text of `long`, moved by its scroller as a browser does. */
let long = 0
const from = (el: Element) => (el.closest('[data-pages]') as HTMLElement | null)?.scrollLeft ?? 0
beforeEach(() => {
  long = 3400
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(1000)
  vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (this: Element) {
    const at = this.matches('span.block') ? long : Number((this as HTMLElement).dataset.x ?? 0)
    const left = this.matches('[data-pages]') ? 0 : at - from(this)
    return { left, right: left + 1000, top: 0, bottom: 0, width: 1000, height: 0 } as DOMRect
  })
  vi.spyOn(Element.prototype, 'getClientRects').mockReturnValue([] as unknown as DOMRectList)
  Element.prototype.scrollTo = function (this: Element, to?: ScrollToOptions | number) {
    this.scrollLeft = (to as ScrollToOptions).left ?? 0
    fireEvent.scroll(this)
  } as Element['scrollTo']
})
afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
  localStorage.clear()
})

const start = () => {
  const onTurn = vi.fn()
  render(
    <Pages words={words} onTurn={onTurn}>
      <p data-x="2100">Far</p>
      <a href="#x">A link</a>
    </Pages>,
  )
  return onTurn
}
const at = () => screen.getByRole('status').textContent
const tap = (x: number, on: Element = screen.getByText('Far')) => {
  const down = new MouseEvent('pointerdown', { bubbles: true })
  Object.defineProperty(down, 'pointerType', { value: 'touch' })
  fireEvent(on, down)
  fireEvent.click(on, { clientX: x })
}

it('turns with the keys and the arrows, and stops at the ends', () => {
  const onTurn = start()
  expect(at()).toBe('1–2 / 7')
  fireEvent.keyDown(document.body, { key: 'ArrowLeft' })
  expect(at()).toBe('1–2 / 7')
  fireEvent.keyDown(document.body, { key: ' ' })
  expect(at()).toBe('3–4 / 7')
  expect(onTurn).toHaveBeenLastCalledWith({ read: 33, on: true })
  fireEvent.click(screen.getByRole('button', { name: words.pageNext }))
  for (let i = 0; i < 4; i++) fireEvent.keyDown(document.body, { key: 'PageDown' })
  expect(at()).toBe('7 / 7')
  // At the end the tools are there.
  expect(onTurn).toHaveBeenLastCalledWith({ read: 100, on: false })
})

it('turns with a tap at the sides, and brings the tools with one in the middle', () => {
  const onTurn = start()
  tap(950)
  expect(at()).toBe('3–4 / 7')
  tap(500)
  expect(onTurn).toHaveBeenLastCalledWith({ read: 33, on: false })
  tap(50)
  expect(at()).toBe('1–2 / 7')
  tap(950, screen.getByRole('link'))
  expect(at()).toBe('1–2 / 7')
  // A mouse that clicks a text only clicks.
  fireEvent(screen.getByText('Far'), new MouseEvent('pointerdown', { bubbles: true }))
  fireEvent.click(screen.getByText('Far'), { clientX: 950 })
  expect(at()).toBe('1–2 / 7')
})

it('goes to the page of an element, also of a text that has just come', () => {
  start()
  long = 5200
  act(() => bring(screen.getByText('Far')))
  expect(at()).toBe('5–6 / 11')
})
