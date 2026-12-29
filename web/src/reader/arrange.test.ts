import { describe, expect, it } from 'vitest'
import type { Arranged, Source } from '../api'
import { arrangedOf, dropped, inOrder, stepped } from './arrange'

const all: Arranged[] = [
  { folder: 'Air', sources: ['ant', 'bee'] },
  { folder: 'Land', sources: ['cow'] },
  { folder: '', sources: ['dog', 'eel'] },
]
const said = (a?: Arranged[]) => a?.map((f) => `${f.folder}:${f.sources.join(',')}`).join(' ')

describe('the order of folders and sources', () => {
  it('is read from the sources, those in no folder last, and put on them', () => {
    const sources = [
      { id: 'dog', folder: '' },
      { id: 'ant', folder: 'Air' },
      { id: 'cow', folder: 'Land' },
    ] as Source[]
    expect(said(arrangedOf(sources))).toBe('Air:ant Land:cow :dog')
    const next = inOrder(sources, [
      { folder: 'Land', sources: ['dog', 'cow'] },
      { folder: 'Air', sources: ['ant'] },
    ])
    expect(next.map((s) => `${s.folder}/${s.id}`)).toEqual(['Land/dog', 'Land/cow', 'Air/ant'])
  })

  it('changes where something is let go', () => {
    const drop = (m: Parameters<typeof dropped>[1], on: Parameters<typeof dropped>[2]) => said(dropped(all, m, on))
    // Among its own, it takes the place of what is under it, from above and from below.
    expect(drop({ source: 'ant' }, { source: 'bee' })).toBe('Air:bee,ant Land:cow :dog,eel')
    expect(drop({ source: 'bee' }, { source: 'ant' })).toBe('Air:bee,ant Land:cow :dog,eel')
    // Into a folder by its name or by one of its sources, and out of it.
    expect(drop({ source: 'dog' }, { folder: 'Land' })).toBe('Air:ant,bee Land:cow,dog :eel')
    expect(drop({ source: 'dog' }, { source: 'bee' })).toBe('Air:ant,dog,bee Land:cow :eel')
    expect(drop({ source: 'cow' }, { folder: '' })).toBe('Air:ant,bee Land: :dog,eel,cow')
    // A folder among the folders; those in none stay last.
    expect(drop({ folder: 'Land' }, { folder: 'Air' })).toBe('Land:cow Air:ant,bee :dog,eel')
    expect(drop({ folder: 'Air' }, { source: 'eel' })).toBe('Land:cow Air:ant,bee :dog,eel')
    // Where it is already, nothing.
    expect(drop({ source: 'ant' }, { source: 'ant' })).toBeUndefined()
    expect(drop({ source: 'ant' }, { folder: 'Air' })).toBeUndefined()
    expect(drop({ folder: 'Land' }, { folder: 'Land' })).toBeUndefined()
  })

  it('changes one step at a time, through the folders', () => {
    const step = (m: Parameters<typeof stepped>[1], by: 1 | -1) => said(stepped(all, m, by))
    expect(step({ source: 'ant' }, 1)).toBe('Air:bee,ant Land:cow :dog,eel')
    expect(step({ source: 'bee' }, 1)).toBe('Air:ant Land:bee,cow :dog,eel')
    expect(step({ source: 'dog' }, -1)).toBe('Air:ant,bee Land:cow,dog :eel')
    expect(step({ source: 'ant' }, -1)).toBeUndefined()
    expect(step({ source: 'eel' }, 1)).toBeUndefined()
    expect(step({ folder: 'Air' }, 1)).toBe('Land:cow Air:ant,bee :dog,eel')
    expect(step({ folder: 'Land' }, 1)).toBeUndefined()
    expect(step({ folder: 'Air' }, -1)).toBeUndefined()
  })
})
