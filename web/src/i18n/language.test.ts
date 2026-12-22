import { afterEach, describe, expect, it } from 'vitest'
import { languagePreference, preferredLanguages, saveLanguagePreference } from './language'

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
})
