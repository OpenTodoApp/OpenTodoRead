// @vitest-environment jsdom
import { afterEach, expect, test, vi } from 'vitest'
import { setSummaryDefault, summaryDefault } from './summaryLanguage'

afterEach(() => {
  vi.restoreAllMocks()
  localStorage.clear()
})

test('starts from the language of the app, and remembers another', () => {
  expect(summaryDefault()).toBe('interface')
  setSummaryDefault('uk')
  expect(summaryDefault()).toBe('uk')
  localStorage.setItem('otr.summary-language', 'xx')
  expect(summaryDefault()).toBe('interface')
})

test('does without storage', () => {
  vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
    throw new Error('no')
  })
  vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
    throw new Error('no')
  })
  setSummaryDefault('uk')
  expect(summaryDefault()).toBe('interface')
})
