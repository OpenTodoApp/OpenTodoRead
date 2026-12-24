import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { parseSync, Visitor } from 'rolldown/utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { Button, Icon } from '.'
import { Tips } from './Tips'

describe('tips', () => {
  beforeEach(() => void vi.useFakeTimers())
  afterEach(() => {
    cleanup()
    vi.useRealTimers()
  })
  // The test DOM knows no popovers and hides them.
  const box = () => screen.queryByRole('tooltip', { hidden: true })
  const tip = () => box()?.textContent
  const wait = (ms: number) => act(() => void vi.advanceTimersByTime(ms))
  const show = () =>
    render(
      <>
        <Button aria-label="Search" aria-keyshortcuts="/">
          <Icon name="search" />
        </Button>
        <Button aria-label="Settings">
          <Icon name="settings" />
        </Button>
        <Button aria-label="Save the page">Save</Button>
        <span data-tip="The whole reason">Why</span>
        <Tips />
      </>,
    )
  const over = (el: Element, pointerType = 'mouse') => fireEvent.pointerOver(el, { pointerType })

  it('says the name and the key of an icon after a moment, and the next one at once', () => {
    show()
    over(screen.getByLabelText('Search').querySelector('svg')!)
    wait(300)
    expect(tip()).toBeUndefined()
    wait(200)
    expect(tip()).toBe('Search/')
    over(screen.getByLabelText('Settings'))
    wait(1)
    expect(tip()).toBe('Settings')
    fireEvent.pointerDown(screen.getByLabelText('Settings'))
    expect(tip()).toBeUndefined()
  })

  it('says nothing over a button with words or under a finger', () => {
    show()
    over(screen.getByText('Save'))
    wait(1000)
    expect(tip()).toBeUndefined()
    over(screen.getByLabelText('Search'), 'touch')
    wait(1000)
    expect(tip()).toBeUndefined()
  })

  it('shows and describes what has more to say, until Escape', () => {
    show()
    const why = screen.getByText('Why')
    over(why)
    wait(500)
    expect(tip()).toBe('The whole reason')
    expect(why.getAttribute('aria-describedby')).toBe(box()?.id)
    fireEvent.keyDown(document.body, { key: 'Escape' })
    expect(tip()).toBeUndefined()
    expect(why.hasAttribute('aria-describedby')).toBe(false)
  })

  it('shows at once on the control the keyboard reaches, and not where a dialog puts the focus', () => {
    show()
    fireEvent.focusIn(screen.getByLabelText('Search'))
    expect(tip()).toBeUndefined()
    fireEvent.keyDown(document.body, { key: 'Tab' })
    fireEvent.focusIn(screen.getByLabelText('Search'))
    expect(tip()).toBe('Search/')
  })
})

it('every icon button has a name to show, and no control uses the title of the browser', () => {
  const src = join(__dirname, '..')
  const bad: string[] = []
  for (const f of readdirSync(src, { recursive: true, encoding: 'utf8' })) {
    if (!f.endsWith('.tsx') || /\.test\.|^proposals/.test(f)) continue
    const code = readFileSync(join(src, f), 'utf8')
    new Visitor({
      JSXOpeningElement(el) {
        const tag = el.name.type === 'JSXIdentifier' ? el.name.name : ''
        if (!/^([a-z]|Button$|SidebarItem$)/.test(tag) || tag === 'iframe') return
        const attrs = new Map(
          el.attributes.flatMap((a) =>
            a.type === 'JSXAttribute' && a.name.type === 'JSXIdentifier' ? [[a.name.name, a] as const] : [],
          ),
        )
        const where = `${f}:${code.slice(0, el.start).split('\n').length}`
        if (attrs.has('title')) bad.push(`${where}: data-tip, not title`)
        const look = attrs.get('className')
        if (look && code.slice(look.start, look.end).includes('ui-btn--icon') && !attrs.has('aria-label'))
          bad.push(`${where}: an icon button without aria-label`)
      },
    }).visit(parseSync(f, code).program)
  }
  expect(bad).toEqual([])
})
