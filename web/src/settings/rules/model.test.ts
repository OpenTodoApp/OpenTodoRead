import { describe, expect, it } from 'vitest'
import { around, bodyOf, draftOf, parts } from './model'

describe('the words found in a text', () => {
  it('finds them as the server does', () => {
    expect(parts('Perché SQLite, e sqlite3', ['sqlite'])).toEqual(['Perché ', 'SQLite', ', e ', 'sqlite', '3'])
    expect(parts('Un CAFÉ caro', ['cafe'])).toEqual(['Un ', 'CAFÉ', ' caro'])
    expect(parts('She said AI', ['"AI"'])).toEqual(['She said ', 'AI', ''])
    expect(parts('C++ and vitamin C', ['"C++"'])).toEqual(['', 'C++', ' and vitamin C'])
    expect(parts('😀 İzmir go', ['go'])).toEqual(['😀 İzmir ', 'go', ''])
    expect(parts('nothing', ['', '""'])).toEqual(['nothing'])
  })
  it('shows a long text from a little before the first', () => {
    expect(around('word '.repeat(30) + 'here it is', ['here'])?.slice(0, 2)).toEqual([
      '…' + ' word'.repeat(6) + ' ',
      'here',
    ])
    expect(around('nothing', ['here'])).toBeUndefined()
  })
})

it('leaves out what is not filled in, and is nothing with only words to leave out', () => {
  const none = { field: 'title', values: [] } as const
  const not = { field: 'title', not: true, values: ['x'] } as const
  const then = [{ do: 'read' as const }]
  expect(
    bodyOf(
      draftOf({
        when: [
          { ...none, values: [] },
          { ...not, values: ['x'] },
        ],
        then,
      }),
    ),
  ).toBeUndefined()
  expect(
    bodyOf(
      draftOf({
        when: [
          { field: 'longer', minutes: 5 },
          { ...none, values: [] },
        ],
        then,
      }),
    ),
  ).toEqual({
    when: [{ field: 'longer', minutes: 5 }],
    then,
  })
})
