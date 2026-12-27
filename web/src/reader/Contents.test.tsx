import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Item } from '../api'
import { en as words } from '../i18n/words'
import { PlayerContext } from '../player/usePlayer'
import { still } from '../player/still'
import { ArticleView } from './ArticleView'
import { chaptersOf } from './contents'

const text = (html: string) => {
  const el = document.createElement('div')
  el.innerHTML = html
  return el
}
const p = (n: number) => `<p>${'a'.repeat(n)}</p>`

describe('the chapters of a text', () => {
  it('are its headings, with the minutes of each and of those under it', () => {
    const book = text(
      `${p(100)}<h1>Part one</h1><h2>The <em>rock</em></h2>${p(200)}<h3>Steps</h3>${p(100)}<h2>Fog</h2>${p(600)}`,
    )
    expect(chaptersOf(book, 100)).toEqual([
      { name: 'Part one', depth: 0, minutes: undefined, at: 0 },
      { name: 'The rock', depth: 1, minutes: 30, at: 1 },
      { name: 'Steps', depth: 2, minutes: 10, at: 2 },
      { name: 'Fog', depth: 1, minutes: 60, at: 3 },
    ])
  })

  it('are none in a short text, or with fewer than three names', () => {
    const three = '<h2>A</h2><h2>B</h2><h2>C</h2>'
    expect(chaptersOf(text(three + p(9)), 9)).toEqual([])
    expect(chaptersOf(text(three + p(9)))).toEqual([])
    expect(chaptersOf(text(three + p(9)), 10)).toHaveLength(3)
    expect(chaptersOf(text(`<h2>A</h2><h2>B</h2><h2> </h2>${p(9)}`), 10)).toEqual([])
  })

  it('are only words, and not too long, too many or too deep, whatever the file says', () => {
    const [long, marked] = chaptersOf(
      text(
        `<h2>${'x'.repeat(5000)}</h2><h2>&lt;img src=x&gt; <a href="https://example.com">out</a></h2><h2>C</h2>${p(9)}`,
      ),
      60,
    )
    expect(long.name).toBe(`${'x'.repeat(120)}…`)
    expect(marked.name).toBe('<img src=x> out')
    const deep = chaptersOf(text(`<h1>1</h1><h2>2</h2><h3>3</h3><h4>4</h4><h5>5</h5>${p(9)}`), 60)
    expect(deep.map((c) => c.name)).toEqual(['1', '2', '3'])
    expect(chaptersOf(text('<h2>A</h2>'.repeat(5000) + p(9)), 60)).toHaveLength(300)
    // Of too many, the deepest go first.
    const wide = chaptersOf(text(`<h1>Part</h1>${'<h2>A</h2>'.repeat(99)}`.repeat(4) + p(9)), 60)
    expect(wide.map((c) => c.name)).toEqual(['Part', 'Part', 'Part', 'Part'])
  })
})

const went: string[] = []
/** The heading at the top of the page: those before it have gone by. */
let top = 'Two'
/** Where the pane that scrolls starts in the window. */
let pane = 0
beforeEach(() => {
  pane = 0
  went.length = 0
  localStorage.clear()
  vi.stubGlobal('matchMedia', () => ({ matches: true, addEventListener: () => {}, removeEventListener: () => {} }))
  vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (this: Element) {
    const order = ['One', 'Two', 'Three']
    if (this.tagName === 'ARTICLE') return { top: pane, bottom: 800, height: 800, left: 0, right: 600 } as DOMRect
    const y = (order.indexOf(this.textContent ?? '') - order.indexOf(top)) * 500 + pane + 72
    return { top: y, bottom: y + 20, height: 20, left: 0, right: 600 } as DOMRect
  })
  Element.prototype.scrollIntoView = function (this: Element) {
    went.push(`${this.tagName} ${this.textContent}`)
  }
})
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

const nothing = () => {}
const view = (over: Partial<Item> = {}) => (
  <ArticleView
    words={words}
    lang="en"
    ai={false}
    onSummarise={nothing}
    onAbout={nothing}
    item={
      {
        id: 1,
        title: 'Tides',
        source: 'Saved',
        url: '',
        file: 'application/epub+zip',
        content: `<h2>One</h2>${p(50)}<h2>Two</h2>${p(50)}<h2>Three</h2>${p(100)}`,
        minutes: 40,
        labels: [],
        ...over,
      } as Item
    }
    labels={[]}
    similar={[]}
    onOpen={nothing}
    onBack={nothing}
    onPatch={nothing}
    onLabel={nothing}
    onRemoveAILabels={nothing}
    onKeep={nothing}
    onMark={nothing}
    onMarkNote={nothing}
    onUnmark={nothing}
  />
)
const button = () => screen.queryByRole('button', { name: words.contents })
const rows = () => within(screen.getByRole('navigation', { name: words.contents })).getAllByRole('button')

describe('the contents of an article', () => {
  it('mark the chapter being read, and go to the one pressed', () => {
    render(view())
    fireEvent.click(button()!)
    expect(rows().map((r) => r.textContent)).toEqual(['One10 min', 'Two10 min', 'Three20 min'])
    expect(rows().map((r) => r.getAttribute('aria-current'))).toEqual([null, 'location', null])
    expect(document.activeElement).toBe(rows()[1])
    went.length = 0
    fireEvent.click(rows()[2])
    expect(went).toEqual(['H2 Three'])
    expect(document.activeElement?.textContent).toBe('Three')
    expect(screen.queryByRole('navigation', { name: words.contents })).toBeNull()
  })

  it('mark the chapter gone to in a pane that starts below the top of the window', () => {
    pane = 9
    render(<article>{view()}</article>)
    fireEvent.click(button()!)
    expect(rows().map((r) => r.getAttribute('aria-current'))).toEqual([null, 'location', null])
  })

  it('close with Escape, and the button has the focus again', () => {
    render(view())
    fireEvent.click(button()!)
    fireEvent.keyDown(document.activeElement!, { key: 'Escape' })
    expect(screen.queryByRole('navigation', { name: words.contents })).toBeNull()
    expect(document.activeElement).toBe(button())
  })

  it('are in a sheet on a phone', () => {
    vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener: () => {}, removeEventListener: () => {} }))
    render(view())
    fireEvent.click(button()!)
    expect(screen.getByRole('dialog', { name: words.contents })).toBeTruthy()
    fireEvent.click(rows()[0])
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(went.at(-1)).toBe('H2 One')
  })

  it('take the place of Listen, which goes to the sheet', () => {
    const say = vi.fn()
    const { rerender } = render(<PlayerContext value={still(null, { say })}>{view()}</PlayerContext>)
    expect(screen.queryByRole('button', { name: words.listen })).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: words.moreActions }))
    fireEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: words.listen }))
    expect(say).toHaveBeenCalledOnce()
    expect(screen.queryByRole('dialog')).toBeNull()
    rerender(<PlayerContext value={still(null, { say })}>{view({ id: 2, minutes: 4 })}</PlayerContext>)
    expect(screen.getByRole('button', { name: words.listen })).toBeTruthy()
  })

  it('are not in a short article, nor in an episode', () => {
    const { rerender } = render(view({ minutes: 4 }))
    expect(button()).toBeNull()
    rerender(view({ id: 2, enclosureUrl: 'https://example.com/a.mp3', enclosureType: 'audio/mpeg' }))
    expect(button()).toBeNull()
    rerender(view({ id: 3 }))
    expect(button()).toBeTruthy()
  })
})
