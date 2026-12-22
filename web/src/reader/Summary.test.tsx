// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, expect, test, vi } from 'vitest'
import { en as words } from '../i18n/words'
import { Summary } from './Summary'

test('changes the summary language and requests a new summary', () => {
  const onLanguage = vi.fn()
  const onRegenerate = vi.fn()
  render(
    <Summary
      words={words}
      source="One."
      item={{ id: 7, url: '' }}
      language="en"
      onLanguage={onLanguage}
      onRegenerate={onRegenerate}
    />,
  )
  fireEvent.change(screen.getByRole('combobox', { name: 'Summary language' }), { target: { value: 'uk' } })
  expect(onLanguage).toHaveBeenCalledWith('uk')
  fireEvent.click(screen.getByRole('button', { name: 'Regenerate' }))
  expect(onRegenerate).toHaveBeenCalledOnce()
})

const item = { id: 7, url: 'https://example.org/a_(b)' }

afterEach(() => {
  localStorage.clear()
  cleanup()
  vi.unstubAllGlobals()
})

test('copies the text or the Markdown, and says so', async () => {
  const writeText = vi.fn(() => Promise.resolve())
  vi.stubGlobal('navigator', { clipboard: { writeText } })
  render(<Summary words={words} source={'**Yes.**\n\n- One.'} item={item} />)
  fireEvent.click(screen.getByRole('button', { name: words.copy }))
  await vi.waitFor(() => expect(screen.getByRole('status').textContent).toBe(words.copied))
  expect(writeText).toHaveBeenLastCalledWith('Yes.\n\n• One.')
  fireEvent.click(screen.getByRole('button', { name: words.copyMarkdown }))
  await vi.waitFor(() => expect(writeText).toHaveBeenLastCalledWith('**Yes.**\n\n- One.'))
})

test('says when the browser does not allow copying', async () => {
  vi.stubGlobal('navigator', {})
  render(<Summary words={words} source="One." item={item} />)
  fireEvent.click(screen.getByRole('button', { name: words.copy }))
  await screen.findByText(words.copyFailed)
})

test('takes along the links the person chose, and remembers them', async () => {
  const writeText = vi.fn(() => Promise.resolve())
  vi.stubGlobal('navigator', { clipboard: { writeText } })
  const { unmount } = render(<Summary words={words} source="**Yes.**" item={item} />)
  const here = `${location.origin}/?item=7`
  fireEvent.click(screen.getByRole('button', { name: words.readLink }))
  fireEvent.click(screen.getByRole('button', { name: words.copy }))
  await vi.waitFor(() => expect(writeText).toHaveBeenLastCalledWith(`Yes.\n\nOpenTodo Read: ${here}`))
  fireEvent.click(screen.getByRole('button', { name: words.originalLink }))
  fireEvent.click(screen.getByRole('button', { name: words.copy }))
  await vi.waitFor(() =>
    expect(writeText).toHaveBeenLastCalledWith(
      `Yes.\n\nOriginal article: https://example.org/a_(b)\nOpenTodo Read: ${here}`,
    ),
  )
  unmount()
  render(<Summary words={words} source="**Yes.**" item={item} />)
  expect(screen.getByRole('button', { name: words.originalLink }).getAttribute('aria-pressed')).toBe('true')
  fireEvent.click(screen.getByRole('button', { name: words.copyMarkdown }))
  await vi.waitFor(() =>
    expect(writeText).toHaveBeenLastCalledWith(
      `**Yes.**\n\n[Original article](https://example.org/a_%28b%29) · [OpenTodo Read](${here})`,
    ),
  )
})

test('a letter, without an address, offers only the link to Read', () => {
  localStorage.setItem('otr.summary-links', '{"original":true}')
  render(<Summary words={words} source="One." item={{ id: 7, url: '' }} />)
  expect(screen.queryByRole('button', { name: words.originalLink })).toBeNull()
  expect(screen.getByRole('button', { name: words.readLink }).getAttribute('aria-pressed')).toBe('false')
})
