import { describe, expect, it as test } from 'vitest'
import { ru } from './ru'
import { uk } from './uk'
import { en, it, languageFor } from './words'

describe('words', () => {
  test('every language has every word, and none is empty', () => {
    expect(Object.keys(it).sort()).toEqual(Object.keys(en).sort())
    expect(Object.keys(uk).sort()).toEqual(Object.keys(en).sort())
    expect(Object.keys(ru).sort()).toEqual(Object.keys(en).sort())
    const check = (v: unknown): void => {
      if (typeof v === 'function') return check((v as (...a: unknown[]) => string)(2, 'x', 2))
      if (typeof v === 'string') return void expect(v.trim()).not.toBe('')
      for (const x of Object.values(v as object)) check(x)
    }
    for (const w of [en, it, uk, ru]) check(w)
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
    expect(languageFor(['it-IT', 'en'])).toBe('it')
    expect(languageFor(['de', 'en-GB'])).toBe('en')
    expect(languageFor(['fr'])).toBe('en')
    expect(languageFor(['uk-UA', 'en'])).toBe('uk')
    expect(languageFor(['en', 'uk'])).toBe('en')
    expect(languageFor(['ru-RU', 'en'])).toBe('ru')
    expect(languageFor(['de', 'UK-ua'])).toBe('uk')
  })
  test('Ukrainian intervals show whole hours only and use Ukrainian plural forms', () => {
    expect(uk.every(1)).toBe('Щохвилини')
    expect(uk.every(5)).toBe('Кожні 5 хвилин')
    expect(uk.every(59)).toBe('Кожні 59 хвилин')
    expect(uk.every(60)).toBe('Щогодини')
    expect(uk.every(65)).toBe('Кожні 65 хвилин')
    expect(uk.every(90)).toBe('Кожні 90 хвилин')
    expect(uk.every(120)).toBe('Раз на 2 години')
    expect(uk.every(300)).toBe('Раз на 5 годин')
    expect(uk.every(1440)).toBe('Раз на день')
    expect(uk.hits(21)).toBe('21 збіг')
    expect(uk.hits(22)).toBe('22 збіги')
    expect(uk.hits(25)).toBe('25 збігів')
    expect(uk.library.onDay('середа')).toBe('у середу')
    expect(uk.library.onDay('неділя')).toBe('у неділю')
    expect(uk.library.onDay('понеділок')).toBe('у понеділок')
  })
  test('Russian uses its plural forms and the right case of a day', () => {
    expect(ru.highlights(1)).toBe('1 выделение')
    expect(ru.highlights(3)).toBe('3 выделения')
    expect(ru.highlights(11)).toBe('11 выделений')
    expect(ru.highlights(21)).toBe('21 выделение')
    expect(ru.stats.fromSources(21)).toBe('из 21 источника')
    expect(ru.stats.fromSources(22)).toBe('из 22 источников')
    expect(ru.library.onDay('среда')).toBe('в среду')
    expect(ru.library.onDay('вторник')).toBe('во вторник')
    expect(ru.library.onDay('воскресенье')).toBe('в воскресенье')
  })
})
