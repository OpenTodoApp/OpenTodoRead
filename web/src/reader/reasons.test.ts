import { describe, expect, it } from 'vitest'
import type { Item, Source, Today } from '../api'
import { en } from '../i18n/words'
import { stillToRead, whatCounted } from './Day'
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
  saved: false,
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

describe('the day around the five', () => {
  const pick = (id: number, sourceId: string, read = false) => ({
    ...item,
    id,
    sourceId,
    read,
    why: 'x',
    signals: [
      { kind: 'covered' as const, text: '', weight: 3 },
      { kind: 'source' as const, text: '', weight: -1 },
      { kind: 'recent' as const, text: '', weight: 1.5 },
    ],
  })
  const today: Today = {
    by: 'rules',
    pickedAt: '',
    fresh: { articles: 1, sources: 1 },
    upcoming: [],
    picks: [pick(1, 'a'), pick(2, 'b', true)],
  }

  it('sums what the signals weighed, without those that pushed down', () => {
    expect(whatCounted(today)).toEqual([
      { kind: 'covered', share: 1 },
      { kind: 'recent', share: 0.5 },
    ])
    expect(whatCounted({ ...today, picks: [] })).toEqual([])
  })

  it('counts the unread beyond the five by folder, and by source where there is none', () => {
    const source = (id: string, folder: string, unread: number) => ({ id, name: id, folder, unread }) as Source
    const rows = stillToRead(today, [
      source('a', 'News', 4),
      source('b', 'News', 2),
      source('c', '', 9),
      source('d', '', 0),
    ])
    expect(rows).toEqual([
      { name: 'c', n: 9, place: { show: 'unread', source: 'c' } },
      { name: 'News', n: 5, place: { show: 'unread', folder: 'News' } },
    ])
  })
})
