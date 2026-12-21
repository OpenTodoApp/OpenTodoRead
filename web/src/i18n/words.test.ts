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
  test('the first language the device speaks wins', () => {
    expect(wordsFor(['it-IT', 'en'])).toBe(it)
    expect(wordsFor(['de', 'en-GB'])).toBe(en)
    expect(wordsFor(['fr'])).toBe(en)
  })
})
