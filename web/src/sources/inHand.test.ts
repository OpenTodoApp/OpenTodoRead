import { expect, test } from 'vitest'
import { inHand, nameIn } from './inHand'

test('tells one address, several and a subject apart', () => {
  for (const one of [
    'go.dev/blog',
    'https://go.dev/blog',
    '@ada@mare.example',
    'r/selfhosted',
    'localhost:8080/feed',
    'feed:https://a.test/x',
  ]) {
    expect(inHand(one), one).toEqual({ one })
  }
  expect(inHand('Read this: https://quay.test/post.')).toEqual({ one: 'https://quay.test/post' })
  for (const many of [
    'https://a.test, https://b.test',
    'a.test\nb.test',
    'a.test b.test',
    'Read these:\nquay.test\ntern.test',
    '<opml></opml>',
  ]) {
    expect(inHand(many), many).toEqual({ many })
  }
  for (const no of ['', 'physics', 'fisica spiegata bene', 'node.js at work', 'sea birds\nlighthouses']) {
    expect(inHand(no), no).toEqual({})
  }
})

test('finds the name in the address of a closed network', () => {
  expect(nameIn('https://www.instagram.com/national_park/')).toBe('national park')
  expect(nameIn('https://www.linkedin.com/company/quay-labs/posts')).toBe('quay labs')
  expect(nameIn('https://www.tiktok.com/@gull?lang=en')).toBe('gull')
  expect(nameIn('https://x.com')).toBe('')
})
