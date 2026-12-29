import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import { en } from '../i18n/words'

afterEach(() => {
  cleanup()
  localStorage.clear()
  vi.resetModules()
})

/** The menu as the app finds it when it starts with what this device kept. */
async function start(kept?: string) {
  if (kept !== undefined) localStorage.setItem('otr.text', kept)
  const { TextLookMenu } = await import('./TextLookMenu')
  const onWidth = vi.fn()
  render(<TextLookMenu words={en} onWidth={onWidth} />)
  fireEvent.click(screen.getByRole('button', { name: en.textLook }))
  return onWidth
}
const root = (name: string) => document.documentElement.style.getPropertyValue(name)
const press = (name: string) => fireEvent.click(screen.getByRole('button', { name }))

it('changes the size step by step, stops at the ends, and remembers', async () => {
  await start()
  expect(root('--read-scale')).toBe('')
  press(en.textSmaller)
  expect(screen.getByRole('status').textContent).toBe('100%')
  for (let i = 0; i < 5; i++) press(en.textLarger)
  expect(screen.getByRole('status').textContent).toBe('150%')
  expect(root('--read-scale')).toBe('1.5')
  cleanup()
  vi.resetModules()
  await start()
  expect(screen.getByRole('status').textContent).toBe('150%')
})

it('makes room for a wider text, and gives it back', async () => {
  const onWidth = await start()
  const width = within(screen.getByRole('radiogroup', { name: en.textWidth }))
  fireEvent.click(width.getByRole('radio', { name: en.textWidths.wide }))
  expect(root('--read-width')).toBe('54rem')
  expect(onWidth).toHaveBeenCalledOnce()
  fireEvent.click(width.getByRole('radio', { name: en.textWidths.default }))
  expect(root('--read-width') + root('--read-pane')).toBe('')
})

it('changes the space between the lines and the typeface, and remembers', async () => {
  await start()
  fireEvent.click(screen.getByRole('radio', { name: en.textSpacings.airy }))
  fireEvent.click(screen.getByRole('radio', { name: en.textFaces.literata }))
  expect(root('--read-leading')).toBe('1.16')
  expect(root('--read-font')).toContain('OpenTodo Literata')
  cleanup()
  vi.resetModules()
  await start()
  expect(screen.getByRole<HTMLInputElement>('radio', { name: en.textFaces.literata }).checked).toBe(true)
  fireEvent.click(screen.getByRole('radio', { name: en.textFaces.default }))
  expect(root('--read-font')).toBe('')
})

it('is read in pages only where it can be', async () => {
  await start('{"flow":"pages"}')
  expect(screen.queryByRole('radio', { name: en.textFlows.pages })).toBeNull()
  cleanup()
  const { TextLookMenu } = await import('./TextLookMenu')
  render(<TextLookMenu words={en} pages />)
  fireEvent.click(screen.getByRole('button', { name: en.textLook }))
  expect(screen.getByRole('radio', { name: en.textFlows.pages }).getAttribute('aria-checked')).toBe('true')
  fireEvent.click(screen.getByRole('radio', { name: en.textFlows.scroll }))
  expect(JSON.parse(localStorage.getItem('otr.text')!).flow).toBe('scroll')
})

it('starts as usual when what was kept cannot be read', async () => {
  await start('{"size":"huge","width":')
  expect(screen.getByRole('status').textContent).toBe('100%')
  cleanup()
  vi.resetModules()
  await start('{"size":"huge","width":"wide"}')
  expect(screen.getByRole('status').textContent).toBe('100%')
  expect(root('--read-width')).toBe('54rem')
})
