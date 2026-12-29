import { describe, expect, it } from 'vitest'
import { nearest, paint, selected, textMap, unpaint, writeBeside } from './marks'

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
    expect(nearest('the cat and the cat', 'the cat', 14)).toEqual({ from: 12, to: 19 })
    expect(nearest('the cat', 'dog', 0)).toBeNull()
    expect(nearest('the cat', ' ', 0)).toBeNull()
  })

  it('takes a selection over sentences, line breaks and paragraphs as the text has it, and paints it', () => {
    const html = '<p>One. Two<br>more.</p><p>Three <b>is</b> here.</p><ul><li>Four</li><li>five.</li></ul>'
    const root = page(html)
    const after = document.createElement('p')
    after.textContent = 'Not of the text.'
    document.body.append(root, after)
    const words = document.createTreeWalker(root, NodeFilter.SHOW_TEXT)
    const nodes: Node[] = []
    while (words.nextNode()) nodes.push(words.currentNode)
    const take = (a: Node, i: number, b: Node, j: number) => {
      window.getSelection()!.setBaseAndExtent(a, i, b, j)
      return selected(root)
    }
    expect(take(nodes[0], 0, nodes[1], 5)).toEqual({ quote: 'One. Two more.', at: 0 })
    const long = take(nodes[1], 0, nodes[6], 4)!
    expect(long).toEqual({ quote: 'more. Three is here. Four five', at: 9 })
    // Three clicks on the last paragraph end at the start of what comes after.
    expect(take(nodes[6], 0, after, 0)).toEqual({ quote: 'five.', at: 35 })
    expect(take(after, 0, after, 1)).toBeNull()
    // A highlight made before, whose paragraphs were joined, is found too.
    for (const quote of [long.quote, 'more.Three is here.Fourfive']) {
      expect(paint(root, [{ id: 1, quote, at: long.at }])).toEqual([])
      expect(Array.from(root.querySelectorAll('mark'), (m) => m.textContent).join('|')).toBe(
        'more.|Three|is|here.|Four|five',
      )
      unpaint(root)
    }
    expect(root.innerHTML).toBe(html)
    root.remove()
    after.remove()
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
