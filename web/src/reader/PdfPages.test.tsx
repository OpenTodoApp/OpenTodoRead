import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Item } from '../api'
import { en as words } from '../i18n/words'
import { ArticleView } from './ArticleView'
import { openPDF } from './pdf'

vi.mock('./pdf', () => ({ openPDF: vi.fn() }))

const destroy = vi.fn(() => Promise.resolve())
const drawn = vi.fn()
const opens = (numPages = 40) =>
  vi.mocked(openPDF).mockReturnValue({
    destroy,
    promise: Promise.resolve({
      numPages,
      getPage: (n: number) =>
        Promise.resolve({
          getViewport: ({ scale }: { scale: number }) => ({ width: 600 * scale, height: 800 * scale }),
          render: () => {
            drawn(n)
            return { promise: Promise.resolve(), cancel: () => {} }
          },
        }),
    }),
  } as never)

// Every page is 800 px high, in a window of 768.
let scrolled = 0
const went: string[] = []
beforeEach(() => {
  scrolled = 0
  went.length = 0
  localStorage.clear()
  vi.clearAllMocks()
  opens()
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(600)
  vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (this: Element) {
    const n = Number(/^Page (\d+) of/.exec(this.getAttribute('aria-label') ?? '')?.[1] ?? 1)
    const top = (n - 1) * 800 - scrolled
    return { top, bottom: top + 800, height: 800, left: 0, right: 600 } as DOMRect
  })
  Element.prototype.scrollIntoView = function (this: Element) {
    went.push(this.getAttribute('aria-label') ?? this.textContent ?? '')
  }
})
afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

const pdf = {
  id: 1,
  title: 'Tides',
  source: 'Saved',
  url: '',
  file: 'application/pdf',
  content: '<p>One</p>',
  labels: [],
}
const nothing = () => {}
const view = (over: Partial<Item> = {}, onPatch: (id: number, p: object) => void = nothing) => (
  <ArticleView
    words={words}
    lang="en"
    ai={false}
    onSummarise={nothing}
    onAbout={nothing}
    item={{ ...pdf, ...over } as Item}
    labels={[]}
    similar={[]}
    onOpen={nothing}
    onBack={nothing}
    onPatch={onPatch}
    onLabel={nothing}
    onRemoveAILabels={nothing}
    onKeep={nothing}
    onMark={nothing}
    onMarkNote={nothing}
    onUnmark={nothing}
  />
)
const textShown = () => !screen.getByText('One').closest('[hidden]')
const pagesChoice = () => screen.queryByRole('radio', { name: words.filePages })
const scroll = async (to: number) => {
  await act(async () => {
    scrolled = to
    document.dispatchEvent(new Event('scroll'))
    await new Promise((done) => setTimeout(done, 400))
  })
}

describe('the pages of a PDF', () => {
  it('opens as text, and asks for nothing until the pages are chosen', async () => {
    render(view())
    expect(textShown()).toBe(true)
    expect(openPDF).not.toHaveBeenCalled()
    fireEvent.click(pagesChoice()!)
    await screen.findByRole('img', { name: words.filePage(1, 40) })
    expect(openPDF).toHaveBeenCalledWith('/api/v1/items/1/file')
    expect(textShown()).toBe(false)
    fireEvent.click(screen.getByRole('radio', { name: words.fileText }))
    expect(textShown()).toBe(true)
    expect(destroy).toHaveBeenCalled()
  })

  it('is offered only for a PDF', () => {
    render(view({ file: 'application/epub+zip' }))
    expect(pagesChoice()).toBeNull()
  })

  it('is what a PDF without text opens as', async () => {
    render(view({ content: undefined, summary: '' }))
    await screen.findByRole('img', { name: words.filePage(1, 40) })
    expect(pagesChoice()).toBeNull()
  })

  it('draws only the pages near the screen', async () => {
    render(view())
    fireEvent.click(pagesChoice()!)
    await screen.findByRole('img', { name: words.filePage(40, 40) })
    await scroll(0)
    expect(Math.max(...drawn.mock.calls.map(([n]) => n as number))).toBeLessThanOrEqual(3)
    await scroll(800 * 19)
    expect(drawn).toHaveBeenCalledWith(20)
    expect(drawn).not.toHaveBeenCalledWith(10)
    expect(screen.getByRole<HTMLInputElement>('textbox', { name: words.filePageGo(40) }).value).toBe('20')
  })

  it('goes to the page written, the last when there are fewer', async () => {
    render(view())
    fireEvent.click(pagesChoice()!)
    const field = await screen.findByRole('textbox', { name: words.filePageGo(40) })
    fireEvent.change(field, { target: { value: '7' } })
    fireEvent.submit(field)
    fireEvent.change(field, { target: { value: '900' } })
    fireEvent.submit(field)
    fireEvent.change(field, { target: { value: 'x' } })
    fireEvent.submit(field)
    expect(went).toEqual([words.filePage(7, 40), words.filePage(40, 40)])
  })

  it('is as large as asked', async () => {
    render(view())
    fireEvent.click(pagesChoice()!)
    const page = await screen.findByRole('img', { name: words.filePage(1, 40) })
    expect([page.style.width, page.style.height]).toEqual(['600px', '800px'])
    fireEvent.click(screen.getByRole('button', { name: words.galaxy.zoomIn }))
    expect(page.style.width).toBe('900px')
    fireEvent.click(screen.getByRole('button', { name: words.zoomReset(150) }))
    expect(page.style.width).toBe('600px')
  })

  it('marks what was put off as read at the end of the last page', async () => {
    opens(2)
    const onPatch = vi.fn()
    render(view({ later: 'someday' }, onPatch))
    fireEvent.click(pagesChoice()!)
    await screen.findByRole('img', { name: words.filePage(2, 2) })
    await scroll(400)
    expect(onPatch).not.toHaveBeenCalled()
    await scroll(840)
    expect(onPatch).toHaveBeenCalledWith(1, { read: true })
  })

  it('says so when the file cannot be opened', async () => {
    const broken = Promise.reject(new Error('broken'))
    broken.catch(nothing)
    vi.mocked(openPDF).mockReturnValue({ destroy, promise: broken } as never)
    render(view())
    fireEvent.click(pagesChoice()!)
    await screen.findByText(words.filePagesFailed)
  })
})
