import { describe, expect, it as test } from 'vitest'
import { en, it, wordsFor } from './words'

describe('words', () => {
  test('every language has every word, and none is empty', () => {
    expect(Object.keys(it).sort()).toEqual(Object.keys(en).sort())
    const check = (v: unknown): void => {
      if (typeof v === 'function') return check((v as (...a: unknown[]) => string)(2, 'x', 2))
      if (typeof v === 'string') return void expect(v.trim()).not.toBe('')
      for (const x of Object.values(v as object)) check(x)
    }
    for (const w of [en, it]) check(w)
  })
  test('the summary of the sources reads right for none, one and many', () => {
    expect(it.sourcesSummary(1, 0, 0, 0, 0)).toBe('Segui 1 fonte. Nell’ultima settimana non ha scritto niente.')
    expect(it.sourcesSummary(1, 1, 2, 2, 1)).toBe(
      'Segui 1 fonte in 1 cartella. Nell’ultima settimana ha scritto 2 articoli; ne hai aperti 2.',
    )
    expect(it.sourcesSummary(5, 2, 40, 1, 1)).toBe(
      'Segui 5 fonti in 2 cartelle. Nell’ultima settimana hanno scritto 40 articoli; ne hai aperto 1.',
    )
    expect(en.sourcesSummary(5, 2, 40, 10, 2)).toBe(
      'You follow 5 sources in 2 folders. In the last week they wrote 40 articles; you opened 10, most of them (80%) from 2 sources.',
    )
  })
  test('the first language the device speaks wins', () => {
    expect(wordsFor(['it-IT', 'en'])).toBe(it)
    expect(wordsFor(['de', 'en-GB'])).toBe(en)
    expect(wordsFor(['fr'])).toBe(en)
  })
})
