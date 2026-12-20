import { describe, expect, it as test } from 'vitest'
import { en, it, wordsFor } from './words'

describe('words', () => {
  test('every language has every word, and none is empty', () => {
    expect(Object.keys(it).sort()).toEqual(Object.keys(en).sort())
    for (const w of [en, it])
      for (const v of Object.values(w))
        expect((typeof v === 'function' ? (v as (...a: unknown[]) => string)(2, 'x', 2) : v).trim()).not.toBe('')
  })
  test('the first language the device speaks wins', () => {
    expect(wordsFor(['it-IT', 'en'])).toBe(it)
    expect(wordsFor(['de', 'en-GB'])).toBe(en)
    expect(wordsFor(['fr'])).toBe(en)
  })
})
