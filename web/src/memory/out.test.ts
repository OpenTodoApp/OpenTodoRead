import { describe, expect, it } from 'vitest'
import type { Kept } from '../api'
import { linesOf, markdownOf } from './out'

const kept: Kept = {
  id: 1,
  url: 'https://a.example/p_(1)',
  title: 'One [two]\n three',
  source: 'The Site',
  author: 'Bea',
  category: '',
  collections: [],
  keptAt: '',
  note: ' for spring ',
  marks: [
    { id: 1, quote: 'first line\nsecond', at: 0, note: 'mine', createdAt: '', keptId: 1 },
    { id: 2, quote: 'alone', at: 9, createdAt: '', keptId: 1 },
  ],
  markCount: 2,
  noteCount: 1,
}

describe('what goes out of the memory', () => {
  it('is Markdown, with the link, the notes and every highlight', () => {
    expect(markdownOf(kept)).toBe(
      '# [One \\[two\\] three](<https://a.example/p_(1)>)\n\nThe Site · Bea\n\nfor spring\n\n> first line\n> second\n\nmine\n\n> alone\n',
    )
    expect(markdownOf({ ...kept, url: '', note: undefined, marks: [], source: 'Bea' })).toBe(
      '# One [two] three\n\nBea\n',
    )
  })

  it('breaks a quote where its words are', () => {
    expect(linesOf('one two three\n\nfour', 7, (s) => s.length)).toEqual(['one two', 'three', 'four'])
    expect(linesOf('incomprehensible a', 5, (s) => s.length)).toEqual(['incomprehensible', 'a'])
  })
})
