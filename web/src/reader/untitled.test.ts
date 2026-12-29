import { expect, it } from 'vitest'
import { untitled } from './untitled'

it('knows a title taken from the text', () => {
  expect(untitled('One day in the harbour we saw…', '<p>One day in</p><p>the harbour we saw a seal.</p>')).toBe(true)
  expect(untitled('good colors', '<p>good colors</p><figure><img src="x"></figure>')).toBe(true)
  expect(untitled('The harbour', '<h2>The harbour</h2><p>One day…</p>')).toBe(false)
  expect(untitled('Wait for it…', '<p>One day</p>')).toBe(false)
  expect(untitled('', '')).toBe(false)
})
