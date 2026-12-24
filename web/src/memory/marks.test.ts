import { describe, expect, it } from 'vitest'
import { nearest, paint, textMap, unpaint, writeBeside } from './marks'

function page(html: string) {
  const root = document.createElement('div')
  root.innerHTML = html
  return root
}

describe('marks', () => {
  it('reads a page as the server does: single spaces, blocks apart', () => {
    expect(textMap(page('<p>One  two</p><p>three\n four</p>')).text).toBe('One two three four')
    expect(textMap(page('<p>a <b>bold</b> word</p>')).text).toBe('a bold word')
  })

  it('finds the nearest of the same words', () => {
    expect(nearest('the cat and the cat', 'the cat', 14)).toBe(12)
    expect(nearest('the cat', 'dog', 0)).toBe(-1)
  })

  it('paints a highlight across tags and blocks, and takes it away', () => {
    const root = page('<p>Keep <em>this part</em></p><p>and that. Not this.</p>')
    expect(paint(root, [{ id: 7, quote: 'this part and that.', at: 5 }])).toEqual([])
    const marks = root.querySelectorAll('mark[data-mark="7"]')
    expect(Array.from(marks, (m) => m.textContent).join('|')).toBe('this part|and that.')
    expect(paint(root, [{ id: 8, quote: 'nowhere', at: 0 }])).toEqual([8])
    unpaint(root)
    expect(root.innerHTML).toBe('<p>Keep <em>this part</em></p><p>and that. Not this.</p>')
  })

  it('writes a note after its paragraph, where it is no part of the text', () => {
    const html = '<p>Keep this.</p><ul><li>And <b>that</b></li></ul>'
    const root = page(html)
    const marks = [
      { id: 1, quote: 'this', at: 5, note: 'why' },
      { id: 2, quote: 'that', at: 15, note: '<i>how</i>' },
      { id: 3, quote: 'Keep', at: 0 },
    ]
    paint(root, marks)
    writeBeside(root, marks, 'Note')
    expect(Array.from(root.children, (c) => c.tagName)).toEqual(['P', 'BUTTON', 'UL', 'BUTTON'])
    expect(root.querySelector('[data-beside="2"]')!.textContent).toBe('<i>how</i>')
    expect(textMap(root).text).toBe('Keep this. And that')
    unpaint(root)
    expect(root.innerHTML).toBe(html)
  })
})
