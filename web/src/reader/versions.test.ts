import { describe, expect, it } from 'vitest'
import type { Item, Version } from '../api'
import { once, otherSources, rowOf, withVersionRead } from './versions'

const version = (id: number, sourceId = `s${id}`): Version => ({
  id,
  sourceId,
  source: sourceId,
  title: 'News',
  published: '2026-12-29T08:00:00Z',
  read: false,
})
const item = (id: number, versions?: Version[], touched?: string): Item => ({
  ...version(id),
  url: '',
  summary: '',
  labels: [],
  versions,
  touched,
})

describe('versions', () => {
  it('counts the other sources, not the articles', () => {
    expect(otherSources(item(1, [version(2, 'a'), version(3, 'a'), version(4, 's1')]))).toBe(1)
    expect(otherSources(item(1))).toBe(0)
  })

  it('leaves out of a list what an article before it already tells, but not what the person touched', () => {
    const list = [item(1, [version(2), version(3)]), item(2), item(3, undefined, '2026-12-29T09:00:00Z'), item(4)]
    expect(once(list).map((i) => i.id)).toEqual([1, 3, 4])
  })

  it('finds the row of a version, and marks it read there', () => {
    const list = [item(1), item(4, [version(5)])]
    expect([rowOf(list, 4), rowOf(list, 5), rowOf(list, 9), rowOf(list, undefined)]).toEqual([1, 1, -1, -1])
    expect(withVersionRead(list[1], 5, true).versions?.[0].read).toBe(true)
    expect(withVersionRead(list[1], 6, true)).toBe(list[1])
  })
})
