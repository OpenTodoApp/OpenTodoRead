// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { readdirSync, readFileSync } from 'node:fs'
import { afterEach, expect, test } from 'vitest'
import { en, it as italian } from '../i18n/words'
import { readMarkdown, type Block, type Span } from '../ui/markdownText'
import { guideLink, guidePage } from './guide'
import { HelpLink } from './HelpLink'
import { PAGES } from './pages'

afterEach(() => {
  cleanup()
  document.documentElement.lang = ''
})

const dir = '../docs/guide'
const pagesIn = (d: string) =>
  readdirSync(d)
    .filter((f) => f.endsWith('.md') && f !== 'README.md')
    .map((f) => f.slice(0, -3))
    .sort()
const links = (spans: Span[]): string[] =>
  spans.flatMap((s) => (s.kind === 'link' ? [s.href] : 'spans' in s ? links(s.spans) : []))
const linksOf = (b: Block) => (b.kind === 'list' ? b.items.flatMap(links) : links(b.spans))

test('the files, the list in the README and the app name the same pages', () => {
  const all = [...PAGES].sort()
  expect(pagesIn(dir)).toEqual(all)
  expect(pagesIn(`${dir}/it`)).toEqual(all)
  const listed = [...readFileSync(`${dir}/README.md`, 'utf8').matchAll(/^- \[(.+)\]\((.+)\.md\)$/gm)]
  expect(listed.map((m) => m[2])).toEqual([...PAGES])
  for (const [, title, page] of listed) expect(guidePage(page as 'memory', 'en').title).toBe(title)
})

test('a page is the same in both languages, uses only what the app draws, and its links lead somewhere', () => {
  for (const page of PAGES) {
    const [one, two] = ['en', 'it'].map((lang) => {
      const { title, body } = guidePage(page, lang)
      expect(title, page).not.toBe('')
      expect(body, page).not.toMatch(/^```|^\||^#\s|^#{3}|!\[|<[a-z]/im)
      const blocks = readMarkdown(body, true)
      for (const href of blocks.flatMap(linksOf)) expect(guideLink(href), `${lang}/${page}: ${href}`).toBeDefined()
      return blocks.map((b) => [b.kind, b.kind === 'list' && b.items.length, linksOf(b)])
    })
    expect(two, page).toEqual(one)
  }
})

test('the question mark opens the page about the screen, and its links stay in the panel', async () => {
  render(<HelpLink words={en} page="library" topic={en.library.title} />)
  fireEvent.click(screen.getByRole('button', { name: 'Help: Library' }))
  await screen.findByRole('heading', { name: 'Library' })
  expect(screen.getByRole('link', { name: en.guideOnWebsite }).getAttribute('href')).toBe(
    'https://read.open-todo.app/docs/guide/library/',
  )
  fireEvent.click(screen.getByRole('button', { name: 'memory' }))
  screen.getByRole('heading', { name: 'Memory' })
  fireEvent.click(screen.getByRole('button', { name: en.guide }))
  expect(screen.getAllByRole('listitem')).toHaveLength(PAGES.length)
  fireEvent.click(screen.getByRole('button', { name: en.close }))
  await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
})

test('in Italian the guide is in Italian', async () => {
  document.documentElement.lang = 'it'
  render(<HelpLink words={italian} page="memory" topic={italian.memory} />)
  fireEvent.click(screen.getByRole('button', { name: 'Aiuto: Memoria' }))
  await screen.findByRole('heading', { name: 'Memoria' })
})
