import { describe, expect, it } from 'vitest'
import type { Item } from '../api'
import { en } from '../i18n/words'
import { reasonsOf } from './reasons'

const item: Item = {
  id: 1,
  sourceId: 'a',
  source: 'Go',
  url: 'https://go.dev',
  title: 'Go',
  summary: '',
  published: '2026-12-22T08:00:00Z',
  read: false,
  labels: [],
}

describe('reasonsOf', () => {
  it('puts the stated signal first, short on the card and whole when asked', () => {
    const signals = [
      { kind: 'recent' as const, text: 'Just out', weight: 2 },
      { kind: 'taste' as const, text: 'You open 10 in 10 of Go', weight: 6 },
    ]
    const r = reasonsOf({ ...item, why: 'You open 10 in 10 of Go', reason: 'taste', signals }, en, 'en')
    expect(r.map((x) => [x.short, x.text])).toEqual([
      [en.short.taste, 'You open 10 in 10 of Go'],
      [en.short.recent, 'Just out'],
    ])
  })

  it('keeps the words of an AI or an agent, which are no signal', () => {
    const r = reasonsOf({ ...item, why: 'fits the prompt', signals: [] }, en, 'en')
    expect(r).toEqual([{ icon: 'sparkles', short: en.short.chosen, text: 'fits the prompt' }])
  })

  it('says of any other article who covers it and which rule collected it, and nothing when there is nothing', () => {
    expect(reasonsOf({ ...item, covered: 3, byRule: 'Databases' }, en, 'en').map((x) => x.short)).toEqual([
      en.short.covered(3),
      'Databases',
    ])
    expect(reasonsOf(item, en, 'en')).toEqual([])
  })
})
