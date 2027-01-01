import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { LabelCount } from '../api'
import { en } from '../i18n/words'
import { clean, insideOf, movedBeside, sameName } from '../reader/collections'
import { EditCollection, sharedBy } from './EditCollection'
import { hueIn } from './hues'
import { hueOf } from '../ui'

const names = ['a', 'a/x', 'a/y', 'b', 'c']
const labels: LabelCount[] = [
  { label: 'Tech', unread: 0, hue: 'pink' },
  { label: 'Tech/Databases', unread: 0 },
  { label: 'Class', unread: 0, shared: true },
]

describe('the names of collections', () => {
  it('go with what is in them', () => {
    expect(movedBeside(names, 'a', 'c', true)).toEqual(['b', 'c', 'a', 'a/x', 'a/y'])
    expect(movedBeside(names, 'c', 'a', false)).toEqual(['c', 'a', 'a/x', 'a/y', 'b'])
    expect(movedBeside(names, 'c', 'a', true)).toEqual(['a', 'a/x', 'a/y', 'c', 'b'])
    expect(movedBeside(names, 'a/y', 'a/x', false)).toEqual(['a', 'a/y', 'a/x', 'b', 'c'])
  })
  it('are read as the server keeps them', () => {
    expect(clean('  Tech /  Big   data/ ')).toBe('Tech/Big data')
    expect(sameName(['Tech/Databases'], 'tech / databases')).toBe('Tech/Databases')
    expect([insideOf('a/b/c'), insideOf('a')]).toEqual(['a/b', ''])
  })
  it('have the colour of the one they are in', () => {
    expect(hueIn({ Tech: 'pink' }, 'Tech/Databases')).toBe('pink')
    expect(hueIn({ Tech: 'pink', 'Tech/Databases': 'lime' }, 'Tech/Databases/SQL')).toBe('lime')
    expect(hueIn({}, 'Tech/Databases')).toBe(hueOf('Tech'))
  })
  it('say whose readers would have them too', () => {
    expect(sharedBy(labels, 'Class/Tech', 'Tech')).toBe('Class')
    expect(sharedBy(labels, 'Class/Old', 'Class/New')).toBeUndefined()
    expect(sharedBy(labels, 'Lessons', 'Class')).toBeUndefined()
  })
})

describe('changing a collection', () => {
  afterEach(cleanup)
  const open = (at?: string, onSave = vi.fn(async () => {})) => {
    render(<EditCollection words={en} labels={labels} at={at} onSave={onSave} onClose={() => {}} />)
    return onSave
  }
  it('puts it inside another, and says who will read it', async () => {
    const save = open('Tech')
    fireEvent.change(screen.getByLabelText(en.shape.inside), { target: { value: 'Class' } })
    expect(screen.getByText(en.shape.shared('Class'))).toBeTruthy()
    // It cannot go inside itself.
    expect(screen.queryByRole('option', { name: 'Tech › Databases' })).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: en.save }))
    await waitFor(() => expect(save).toHaveBeenCalledWith({ to: 'Class/Tech', hue: 'pink', merge: false }))
  })
  it('joins it to the one that has the name', async () => {
    const save = open('Tech')
    fireEvent.change(screen.getByLabelText(en.shape.name), { target: { value: 'class' } })
    fireEvent.click(screen.getByRole('button', { name: en.shape.joinTo('Class') }))
    await waitFor(() => expect(save).toHaveBeenCalledWith({ to: 'Class', hue: 'pink', merge: true }))
  })
  it('makes one, in a colour', async () => {
    const save = open()
    fireEvent.change(screen.getByLabelText(en.shape.name), { target: { value: ' Food ' } })
    fireEvent.click(screen.getByRole('radio', { name: en.hues.orange }))
    fireEvent.click(screen.getByRole('button', { name: en.add }))
    await waitFor(() => expect(save).toHaveBeenCalledWith({ to: 'Food', hue: 'orange', merge: false }))
  })
})
