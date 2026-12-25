import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { en } from '../i18n/words'
import { CommandBar } from './CommandBar'
import { find, LIMIT, type Command } from './commands'

afterEach(cleanup)

const command = (label: string, more: Partial<Command> = {}): Command => ({
  id: label,
  label,
  icon: 'rss',
  group: 'go',
  run: () => {},
  ...more,
})
const names = (list: Command[]) => list.map((c) => c.label)

describe('what answers the words typed', () => {
  it('with nothing typed, is what is always at hand', () => {
    expect(names(find([command('Today'), command('A source', { typed: true })], ' '))).toEqual(['Today'])
  })

  it('puts the name that starts so first, then a word that does, then the rest', () => {
    const all = ['Cargo', 'The Go Blog', 'Go weekly', 'Rust'].map((l) => command(l, { typed: true }))
    expect(names(find(all, 'go'))).toEqual(['Go weekly', 'The Go Blog', 'Cargo'])
    expect(names(find(all, 'blog go'))).toEqual(['The Go Blog'])
    expect(names(find([command('News today'), command('News')], 'news'))).toEqual(['News', 'News today'])
  })

  it('does not mind accents and capitals', () => {
    expect(names(find([command('Più tardi')], 'PIU'))).toEqual(['Più tardi'])
  })

  it('keeps a group together, where its best is, and stops at the limit', () => {
    const all = [command('A news'), command('News', { group: 'follow' }), command('My news', { group: 'follow' })]
    expect(names(find(all, 'news'))).toEqual(['News', 'My news', 'A news'])
    expect(
      find(
        Array.from({ length: 80 }, (_, i) => command(`News ${i}`)),
        'news',
      ),
    ).toHaveLength(LIMIT)
  })
})

describe('the command bar', () => {
  function open(commands: Command[]) {
    const done: string[] = []
    render(
      <CommandBar
        words={en}
        commands={commands.map((c) => ({ ...c, run: () => void done.push(c.label) }))}
        onClose={() => done.push('closed')}
      />,
    )
    return { done, field: screen.getByRole('combobox') }
  }
  const chosen = () => screen.getByRole('option', { selected: true }).textContent

  it('moves with the arrows, around the ends, and runs once it is closed', () => {
    const { done, field } = open([command('One'), command('Two'), command('Three')])
    expect(document.activeElement).toBe(field)
    expect(chosen()).toBe('One')
    fireEvent.keyDown(field, { key: 'ArrowUp' })
    expect(chosen()).toBe('Three')
    fireEvent.keyDown(field, { key: 'ArrowDown' })
    fireEvent.keyDown(field, { key: 'ArrowDown' })
    expect(chosen()).toBe('Two')
    expect(field.getAttribute('aria-activedescendant')).toBe(screen.getByRole('option', { selected: true }).id)
    fireEvent.keyDown(field, { key: 'Enter' })
    expect(done).toEqual(['closed', 'Two'])
  })

  it('says when no name answers, and Enter does nothing', () => {
    const { done, field } = open([command('One')])
    fireEvent.change(field, { target: { value: 'moon' } })
    expect(screen.getByRole('status').textContent).toBe(en.noResults)
    expect(screen.queryByRole('option')).toBeNull()
    fireEvent.keyDown(field, { key: 'ArrowDown' })
    fireEvent.keyDown(field, { key: 'Enter' })
    expect(done).toEqual([])
    fireEvent.change(field, { target: { value: 'on' } })
    expect(chosen()).toBe('One')
  })

  it('leaves Enter to a word still being composed', () => {
    const run = vi.fn()
    const { done, field } = open([command('One', { run })])
    fireEvent.keyDown(field, { key: 'Enter', isComposing: true })
    expect(done).toEqual([])
  })

  it('closes with the key that opened it', () => {
    const { done, field } = open([command('One')])
    fireEvent.keyDown(field, { key: 'k', ctrlKey: true })
    expect(done).toEqual(['closed'])
  })
})
