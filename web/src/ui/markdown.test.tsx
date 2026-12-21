// @vitest-environment jsdom
import { cleanup, render } from '@testing-library/react'
import { afterEach, expect, test } from 'vitest'
import { Markdown, markdownSource, plainText } from '.'

afterEach(cleanup)

const summary = 'One **file** is enough.\n\n- Fast in *most* apps.\n- Uses `WAL`.'

test('a summary is shown formatted, not as its source', () => {
  const { container } = render(<Markdown source={summary} />)
  expect(container.querySelector('p strong')?.textContent).toBe('file')
  expect([...container.querySelectorAll('ul li')].map((x) => x.textContent)).toEqual([
    'Fast in most apps.',
    'Uses WAL.',
  ])
  expect(container.textContent).not.toMatch(/[*`]/)
})

test('the text is copied without marks, and older points become Markdown', () => {
  expect(plainText(summary)).toBe('One file is enough.\n\n• Fast in most apps.\n• Uses WAL.')
  expect(plainText('1. One\n2. Two')).toBe('1. One\n2. Two')
  expect(markdownSource('• One.\n• Two.')).toBe('- One.\n- Two.')
  expect(plainText('• One.\n• Two.')).toBe('• One.\n• Two.')
})

test('what an article makes the model write cannot link, load or run anything', () => {
  const { container } = render(
    <Markdown
      source={'[Sign in](https://evil.example) ![x](https://evil.example/a.png) <img src=x onerror=alert(1)>'}
    />,
  )
  expect(container.querySelector('a, img, script')).toBeNull()
  expect(container.textContent).toBe('Sign in x <img src=x onerror=alert(1)>')
})

test('stars and underscores that are not marks stay', () => {
  for (const s of ['2 * 3 * 4', 'a 5*3 b 4*2', 'snake_case_name', 'C# and **']) expect(plainText(s)).toBe(s)
})
