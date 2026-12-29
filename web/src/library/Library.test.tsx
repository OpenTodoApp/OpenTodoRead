import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import type { ReactElement } from 'react'
import { afterEach, expect, it, vi } from 'vitest'
import { it as words } from '../i18n/words'
import { Recent } from './Library.stories'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})
const show = () => render((Recent.render as unknown as () => ReactElement)())
const w = words.library

it('shows three parts on a phone, and the others behind a button', () => {
  vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener() {}, removeEventListener() {} }))
  show()
  const parts = within(screen.getByRole('group', { name: w.which }))
  expect(parts.getByRole('button', { name: w.tabs.kept })).toBeTruthy()
  expect(parts.queryByRole('button', { name: w.tabs.new })).toBeNull()
  fireEvent.click(parts.getByRole('button', { name: words.more }))
  expect(screen.getByText(w.tabs.new)).toBeTruthy()
  expect(screen.getByText(w.tabs.read)).toBeTruthy()
})

it('shows all five where there is room', () => {
  vi.stubGlobal('matchMedia', () => ({ matches: true, addEventListener() {}, removeEventListener() {} }))
  show()
  const parts = within(screen.getByRole('group', { name: w.which }))
  for (const tab of Object.values(w.tabs)) expect(parts.getByRole('button', { name: tab })).toBeTruthy()
})
