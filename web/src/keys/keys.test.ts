import { afterEach, describe, expect, it, vi } from 'vitest'
import { keyPresses, type Handlers } from './press'
import {
  ARROWS,
  give,
  holder,
  scopeOf,
  sectionsFrom,
  shortcuts,
  shortcutsWith,
  type OwnKeys,
  type Scope,
} from './shortcuts'

afterEach(() => document.body.replaceChildren())

/** Presses keys one after the other, `apart` milliseconds from each other, and says what ran. */
function press(
  keys: (string | KeyboardEventInit)[],
  here: Scope = 'list',
  on: Element = document.body,
  apart = 100,
  own?: OwnKeys,
) {
  const ran: string[] = []
  const handlers: Handlers = Object.fromEntries(shortcuts.map((s) => [s.id, () => void ran.push(s.id)]))
  const listen = keyPresses()
  const taken = keys.map((k, i) => {
    const e = new KeyboardEvent('keydown', {
      bubbles: true,
      cancelable: true,
      ...(typeof k === 'string' ? { key: k } : k),
    })
    Object.defineProperty(e, 'timeStamp', { value: 1000 + i * apart })
    const on1 = (x: Event) => listen(x as KeyboardEvent, here, handlers, shortcutsWith(own))
    addEventListener('keydown', on1)
    on.dispatchEvent(e)
    removeEventListener('keydown', on1)
    return e.defaultPrevented
  })
  return { ran, taken }
}

function add(html: string) {
  document.body.innerHTML = html
  return document.body.querySelector('[data-here]') ?? document.body.firstElementChild!
}

describe('the table of keys', () => {
  it('no two shortcuts want the same key in the same place', () => {
    const places: Scope[][] = [
      ['everywhere', 'list'],
      ['everywhere', 'article'],
    ]
    for (const place of places)
      for (const own of [{}, ARROWS]) {
        const keys = shortcutsWith(own)
          .filter((s) => place.includes(scopeOf(s)))
          .flatMap((s) => [...s.keys] as string[])
        expect(keys.filter((k, i) => keys.indexOf(k) !== i)).toEqual([])
        // g waits for a letter: alone it can do nothing.
        expect(keys).not.toContain('g')
      }
    expect(new Set(shortcuts.map((s) => s.id)).size).toBe(shortcuts.length)
  })

  it('shows the keys of the screen first', () => {
    expect(sectionsFrom('article')[0]).toBe('article')
    expect(sectionsFrom('everywhere')[0]).toBe('everywhere')
    expect(sectionsFrom('list')).toHaveLength(4)
  })
})

describe('a key', () => {
  it('does what it says where the person is', () => {
    expect(press(['j', 'ArrowDown', 'k', 'ArrowUp', 'Enter', 'Escape', '?']).ran).toEqual([
      ...['next', 'next', 'previous', 'previous', 'open', 'leave', 'help'],
    ])
    expect(press(['j', 's', 'Escape', '/'], 'article').ran).toEqual(['nextArticle', 'keep', 'close', 'search'])
    expect(press(['j', 's', '['], 'everywhere').ran).toEqual(['sidebar'])
  })

  it('turns the pages of an article, and leaves its keys to one that scrolls', () => {
    const keys = ['ArrowRight', ' ', 'ArrowLeft', { key: ' ', shiftKey: true }]
    expect(press(keys, 'article').ran).toEqual([...['pageNext', 'pageNext', 'pageBack', 'pageBack']])
    const e = new KeyboardEvent('keydown', { key: 'ArrowDown', cancelable: true })
    keyPresses()(e, 'article', { close: () => {} })
    expect(e.defaultPrevented).toBe(false)
  })

  it('presses the button that has the focus with the space bar', () => {
    expect(press([' '], 'article', add('<button>Listen</button>')).ran).toEqual([])
  })

  it('leaves g to who has places to go', () => {
    const e = [new KeyboardEvent('keydown', { key: 'g' }), new KeyboardEvent('keydown', { key: 't', cancelable: true })]
    const listen = keyPresses()
    for (const k of e) listen(k, 'article', { pageNext: () => {} })
    expect(e[1].defaultPrevented).toBe(false)
  })

  it('keeps its use in the browser when there is nothing to do', () => {
    const e = new KeyboardEvent('keydown', { key: 'ArrowDown', cancelable: true })
    keyPresses()(e, 'list', { next: () => false })
    expect(e.defaultPrevented).toBe(false)
  })

  it('goes to a place after g, in a moment', () => {
    expect(press(['g', 't', 's'], 'article').ran).toEqual(['goToday', 'keep'])
    expect(press(['g', 's'], 'article').ran).toEqual(['goSettings'])
    expect(press(['g', 's'], 'article', document.body, 900).ran).toEqual(['keep'])
    // A letter that leads nowhere is spent: the article is not skipped.
    expect(press(['g', 'x', 'x']).ran).toEqual(['skip'])
  })

  it('is not taken from the browser or the system', () => {
    const held = [{ metaKey: true }, { ctrlKey: true }, { altKey: true }].map((m) => ({ key: 'd', ...m }))
    expect(
      press([
        ...held,
        { key: 'ArrowDown', altKey: true },
        { key: 'ArrowDown', metaKey: true },
        { key: '[', metaKey: true },
      ]).ran,
    ).toEqual([])
    // [ written with AltGr or Option, ? and / with Shift.
    const written = [
      { key: '[', ctrlKey: true, altKey: true },
      { key: '[', altKey: true },
    ]
    expect(press([...written, { key: '?', shiftKey: true }, { key: '/', shiftKey: true }]).ran).toEqual([
      ...['sidebar', 'sidebar', 'help', 'search'],
    ])
  })

  it('is a letter in a field, and belongs to an open dialog', () => {
    expect(press(['j', '?', 'g', 't'], 'list', add('<input>')).ran).toEqual([])
    add('<dialog open></dialog>')
    expect(press(['j', '?', 'Escape']).ran).toEqual([])
  })

  it('opens the command bar also from a field, not over a dialog', () => {
    const k = { key: 'k', ctrlKey: true }
    expect(press([k], 'article', add('<input>'))).toEqual({ ran: ['commands'], taken: [true] })
    expect(
      press([
        { ...k, shiftKey: true },
        { ...k, altKey: true },
        { ...k, metaKey: true },
      ]).ran,
    ).toEqual([])
    add('<dialog open></dialog>')
    expect(press([k])).toEqual({ ran: [], taken: [false] })
  })

  it('stands back for a control that uses it', () => {
    expect(press(['Enter'], 'list', add('<button></button>')).ran).toEqual([])
    const radio = add('<div role="radiogroup"><button data-here></button></div>')
    expect(press(['ArrowDown', 'j'], 'list', radio).ran).toEqual(['next'])
    const used = vi.fn((e: Event) => e.preventDefault())
    const own = add('<div></div>')
    own.addEventListener('keydown', used)
    expect(press(['Escape'], 'article', own).ran).toEqual([])
  })
})

describe("the person's own keys", () => {
  const down = (held: KeyboardEventInit): KeyboardEventInit => ({ key: 'ArrowDown', ...held })

  it('take the place of the first ones, and an empty list turns one off', () => {
    const own = { next: ['n', 'Shift+j'], skip: [] }
    expect(press(['j', 'n', { key: 'J', shiftKey: true }, 'x'], 'list', undefined, 100, own).ran).toEqual([
      'next',
      'next',
    ])
    // Those of the command bar are always there.
    expect(press([{ key: 'k', ctrlKey: true }], 'list', undefined, 100, { commands: ['c'] }).ran).toEqual(['commands'])
  })

  it('stay where the person gave them, also when the app has a use for one later', () => {
    const own = { keep: ['h'] }
    expect(press(['h'], 'article', undefined, 100, own).ran).toEqual(['keep'])
    expect(give(own, 'keep', ['s'])).toEqual({})
  })

  it('are the arrows for everything, for who wants them', () => {
    const list = ['ArrowRight', down({ shiftKey: true }), down({ ctrlKey: true })]
    expect(press(list, 'list').ran).toEqual(['open', 'unreadNext', 'readNext'])
    const article = ['ArrowDown', 'ArrowUp', down({ ctrlKey: true }), down({ shiftKey: true }), 'ArrowLeft', 'j']
    expect(press(article, 'article').ran).toEqual(['pageBack', 'nextArticle'])
    expect(press(article, 'article', undefined, 100, ARROWS).ran).toEqual([
      ...['nextArticle', 'previousArticle', 'readOn', 'unreadOn', 'close', 'nextArticle'],
    ])
  })

  it('mean one thing each where they work', () => {
    expect(holder({}, 'keep', 'm')?.id).toBe('markRead')
    expect(holder({}, 'keep', 'd')).toBeUndefined() // it puts off in a list, and an article is not one
    expect(give({}, 'keep', ['s', 'm'])).toEqual({ keep: ['s', 'm'], markRead: [] })
    expect(give({}, 'search', ['/', 'x'])).toEqual({ search: ['/', 'x'], skip: [] })
    // Back to the first keys, nothing is kept.
    expect(give({ keep: ['a'] }, 'keep', ['s'])).toEqual({})
  })
})
