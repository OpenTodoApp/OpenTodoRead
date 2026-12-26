import { describe, expect, it } from 'vitest'
import { en, it as italian } from '../i18n/words'
import { readFilters, turnFilter, viewName } from './filters'

const [kind, length] = en.filterGroups

describe('the filters of a search', () => {
  it('writes one of each group, and takes it back', () => {
    const podcasts = turnFilter('go "open source"', kind, 'kind:podcast')
    expect(podcasts).toBe('go "open source" kind:podcast')
    expect(turnFilter(podcasts, kind, 'kind:article')).toBe('go "open source" kind:article')
    expect(turnFilter(podcasts, length, 'minutes:<5')).toBe('go "open source" kind:podcast minutes:<5')
    expect(turnFilter(podcasts, kind, 'kind:podcast')).toBe('go "open source"')
  })

  it('names a view, and leaves its words to a search of words', () => {
    expect(viewName(en, 'kind:podcast minutes:<15')).toBe('Podcasts · Under 15 min')
    expect(viewName(italian, 'rust stato:nuovo')).toBe('rust · Da leggere')
    expect(viewName(en, 'rust title:go')).toBe('')
    expect(readFilters(en, '-is:read minutes:<12')).toEqual({ words: '', names: ['-is:read', 'minutes:<12'] })
  })

  it('reads commas and quotes as the server does', () => {
    const typed = 'go collection:"to cite" kind:book,pdf'
    expect(readFilters(en, typed)).toEqual({ words: 'go', names: ['collection:"to cite"', 'Books, PDFs'] })
    expect(turnFilter(typed, kind, 'kind:video')).toBe('go collection:"to cite" kind:video')
    expect(turnFilter(typed, kind, 'kind:pdf')).toBe('go collection:"to cite"')
    expect(readFilters(en, 'site:go.dev collection:“to cite')).toEqual({
      words: '',
      names: ['site:go.dev', 'collection:“to cite'],
    })
  })

  it('offers the same filters in every language', () => {
    expect(italian.filterGroups.map((g) => g.options.length)).toEqual(en.filterGroups.map((g) => g.options.length))
  })
})
