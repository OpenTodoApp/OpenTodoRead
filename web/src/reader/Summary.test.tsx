// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, expect, test, vi } from 'vitest'
import { en as words } from '../i18n/words'
import { Summary } from './Summary'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

test('copies the text or the Markdown, and says so', async () => {
  const writeText = vi.fn(() => Promise.resolve())
  vi.stubGlobal('navigator', { clipboard: { writeText } })
  render(<Summary words={words} source={'**Yes.**\n\n- One.'} />)
  fireEvent.click(screen.getByRole('button', { name: words.copy }))
  await vi.waitFor(() => expect(screen.getByRole('status').textContent).toBe(words.copied))
  expect(writeText).toHaveBeenLastCalledWith('Yes.\n\n• One.')
  fireEvent.click(screen.getByRole('button', { name: words.copyMarkdown }))
  await vi.waitFor(() => expect(writeText).toHaveBeenLastCalledWith('**Yes.**\n\n- One.'))
})

test('says when the browser does not allow copying', async () => {
  vi.stubGlobal('navigator', {})
  render(<Summary words={words} source="One." />)
  fireEvent.click(screen.getByRole('button', { name: words.copy }))
  await screen.findByText(words.copyFailed)
})
