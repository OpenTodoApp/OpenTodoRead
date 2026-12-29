// @vitest-environment jsdom
import { afterEach, expect, test, vi } from 'vitest'
import { summaryLanguage, translateInto, translationLanguage } from './languages'

afterEach(() => {
  vi.restoreAllMocks()
  localStorage.clear()
})

test('start from the language of the app, and remember another', () => {
  expect(summaryLanguage.get()).toBe('interface')
  summaryLanguage.set('original')
  expect(summaryLanguage.get()).toBe('original')
  expect(translateInto('it')).toBe('it')
  translationLanguage.set('es')
  expect(translateInto('it')).toBe('es')
  localStorage.setItem('otr.translation-language', 'original')
  expect(translateInto('it')).toBe('it')
})

test('do without storage', () => {
  vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
    throw new Error('no')
  })
  vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
    throw new Error('no')
  })
  summaryLanguage.set('uk')
  expect(summaryLanguage.get()).toBe('interface')
})
