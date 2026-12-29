import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { en as words } from '../../i18n/words'
import { Rules } from '../Rules'

let ai = true
let calls: { method: string; path: string; body: unknown }[] = []
const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })

beforeEach(() => {
  ai = true
  calls = []
  history.replaceState(null, '', '/settings/rules')
  vi.stubGlobal('fetch', async (path: string, init?: RequestInit) => {
    const body = init?.body ? JSON.parse(String(init.body)) : undefined
    calls.push({ method: init?.method ?? 'GET', path, body })
    if (path === '/api/v1/rules/draft')
      return body.text === 'hello'
        ? json({ error: { code: 'no_rule', message: 'That does not read as a rule.' } }, 422)
        : json({
            rule: { when: [{ field: 'about', values: ['gossip'] }], then: [{ do: 'read' }] },
            left: 'ring a bell',
          })
    if (path === '/api/v1/rules/preview')
      return json({
        ...{ matches: body.ask ? 2 : 40, total: 90, unread: 7, perDay: [], days: 30, items: [], asks: true },
        ...(body.ask && { asked: 20 }),
      })
    if (path === '/api/v1/rules' && init?.method === 'POST')
      return json({ rule: { ...body, id: 'r1', paused: false, hits: 0, waiting: 7 }, applied: 0 }, 201)
    if (path === '/api/v1/rules') return json({ rules: [], ai })
    return json({ sources: [], labels: [], suggestions: [], mutes: [] })
  })
})
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const page = (onNote = vi.fn()) => {
  render(<Rules words={words} me={{ email: '', name: '' }} demo={false} onNote={onNote} onFail={() => {}} />)
  return onNote
}

it('makes a rule from a sentence, tries it, and saves it only when asked', async () => {
  const note = page()
  const say = await screen.findByLabelText(words.ruleSayLabel)
  fireEvent.change(say, { target: { value: 'hello' } })
  fireEvent.keyDown(say, { key: 'Enter' })
  expect((await screen.findByRole('alert')).textContent).toBe('That does not read as a rule.')

  fireEvent.change(say, { target: { value: 'hide gossip and ring a bell' } })
  fireEvent.keyDown(say, { key: 'Enter' })
  expect(await screen.findByDisplayValue('gossip')).toBeTruthy()
  expect(screen.getByDisplayValue('hide gossip and ring a bell')).toBeTruthy()
  expect(screen.getByText(words.ruleLeft('ring a bell'))).toBeTruthy()
  expect(await screen.findByText(words.ruleAsked(20))).toBeTruthy()

  // Changed by hand, the AI reads again only when it is asked to.
  fireEvent.change(screen.getByDisplayValue('gossip'), { target: { value: 'royal gossip' } })
  expect(await screen.findByText(words.ruleAsks(40, 30))).toBeTruthy()
  await waitFor(() => expect(screen.getByRole('button', { name: words.ruleAsk(20) })).toBeTruthy())
  expect(calls.filter((c) => (c.body as { ask?: boolean })?.ask)).toHaveLength(1)
  expect(calls.some((c) => c.method === 'POST' && c.path === '/api/v1/rules')).toBe(false)

  fireEvent.click(screen.getByRole('button', { name: words.addRule }))
  await waitFor(() => expect(note).toHaveBeenCalledWith(`${words.ruleKept(0)} ${words.ruleWaiting(7)}.`))
  expect(await screen.findByText(words.ruleWaiting(7))).toBeTruthy()
})

it('has every other block, and nothing of the AI, without one', async () => {
  ai = false
  page()
  await screen.findByText(words.ruleReady)
  expect(screen.queryByLabelText(words.ruleSayLabel)).toBeNull()
  fireEvent.click(screen.getByRole('button', { name: words.newRule }))
  expect(await screen.findByRole('button', { name: words.ruleFields.length })).toBeTruthy()
  expect(screen.queryByRole('button', { name: words.ruleFields.about })).toBeNull()
})
