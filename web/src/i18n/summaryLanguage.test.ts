// @vitest-environment jsdom
import { afterEach, expect, test } from 'vitest'
import { readSummaryPreference, resolveSummaryLanguage, saveSummaryPreference, summaryOptions } from './summaryLanguage'

afterEach(() => localStorage.clear())

test('defaults to the interface language, including Ukrainian', () => {
  expect(resolveSummaryLanguage('en')).toBe('en')
  expect(resolveSummaryLanguage('it')).toBe('it')
  expect(resolveSummaryLanguage('uk')).toBe('uk')
  expect(resolveSummaryLanguage('unknown')).toBe('en')
})

test('remembers an independent summary preference and validates it', () => {
  saveSummaryPreference('uk')
  expect(readSummaryPreference()).toBe('uk')
  expect(resolveSummaryLanguage('en')).toBe('uk')
  saveSummaryPreference('original')
  expect(resolveSummaryLanguage('it')).toBe('original')
  localStorage.setItem('otr.summary-language', 'unknown')
  expect(readSummaryPreference()).toBe('interface')
  expect(summaryOptions('uk').map((o) => o.value)).toEqual(['original', 'en', 'it', 'uk'])
})
