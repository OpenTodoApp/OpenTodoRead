import { afterEach, describe, expect, it } from 'vitest'
import { languagePreference, loadWords, preferredLanguages, saveLanguagePreference } from './language'
import { ru } from './ru'
import { uk } from './uk'
import { en, it as italian } from './words'

afterEach(() => saveLanguagePreference('device'))

describe('interface language', () => {
  it('uses the device language by default and remembers or clears the override', () => {
    saveLanguagePreference('device')
    expect(languagePreference()).toBe('device')
    expect(preferredLanguages(['uk-UA', 'en'])).toEqual(['uk-UA', 'en'])
    saveLanguagePreference('en')
    expect(preferredLanguages(['uk-UA'])).toEqual(['en'])
    saveLanguagePreference('uk')
    expect(preferredLanguages(['en'])).toEqual(['uk'])
    saveLanguagePreference('device')
    expect(preferredLanguages(['it'])).toEqual(['it'])
  })
  it('has the words of each language', async () => {
    expect(await loadWords('en')).toBe(en)
    expect(await loadWords('it')).toBe(italian)
    expect(await loadWords('uk')).toBe(uk)
    expect(await loadWords('ru')).toBe(ru)
  })
})
