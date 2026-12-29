import { expect, it } from 'vitest'
import { asFile, isAddress, named } from './pasted'

it('tells an address from a text', () => {
  for (const s of ['https://a.example/x', 'go.dev/blog', ' example.com ']) expect(isAddress(s)).toBe(true)
  for (const s of ['', 'Hello.', 'and so on...', 'see go.dev now', 'ada@a.example', 'and/or'])
    expect(isAddress(s)).toBe(false)
})

it('names a pasted text by its first line', async () => {
  const f = asFile('# Tides and/or winds\n\nHigh at **six**.')
  expect(f.name).toBe('Tides and∕or winds.md')
  expect(await f.text()).toBe('High at **six**.')
  const plain = asFile('Only one line.')
  expect(plain.name).toBe('Only one line..txt')
  const long = asFile('word '.repeat(40))
  expect(long.name).toMatch(/^word .{70,}…\.txt$/)
  expect((await long.text()).startsWith('word word')).toBe(true)
})

it('names a picture from the clipboard', () => {
  expect(named(new File([], 'image.png', { type: 'image/png' }), 'Picture').name).toBe('Picture.png')
  expect(named(new File([], 'boat.png', { type: 'image/png' }), 'Picture').name).toBe('boat.png')
})
