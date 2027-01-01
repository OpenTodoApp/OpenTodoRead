import { cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'
import type { RuleBody } from '../../api'
import { en } from '../../i18n/words'
import { Builder } from './Builder'
import { bodyOf, draftOf } from './model'
import { Trial } from './Trial'

afterEach(cleanup)

const body: RuleBody = { when: [{ field: 'paid' }], then: [{ do: 'read' }] }

it('adds the block of a paywall with nothing to fill in, and turns it around', () => {
  const onChange = vi.fn()
  const draft = draftOf(body)
  const { rerender } = render(
    <Builder words={en} draft={draft} sources={[]} labels={[]} ai={false} onChange={onChange} />,
  )
  fireEvent.change(screen.getByRole('combobox', { name: en.ruleOpOf(en.ruleFields.paid) }), {
    target: { value: 'not' },
  })
  expect(onChange.mock.lastCall![0].when).toEqual([expect.objectContaining({ field: 'paid', not: true })])
  // One says it all: a second could only repeat it, or say the opposite.
  const add = () => within(screen.getByRole('group', { name: en.ruleAddCondition }))
  expect(add().queryByRole('button', { name: en.ruleFields.paid })).toBeNull()
  rerender(
    <Builder words={en} draft={{ ...draft, when: [] }} sources={[]} labels={[]} ai={false} onChange={onChange} />,
  )
  fireEvent.click(add().getByRole('button', { name: en.ruleFields.paid }))
  expect(onChange.mock.lastCall![0].when).toEqual([expect.objectContaining({ field: 'paid' })])
  expect(bodyOf(draft)).toEqual(body)
  // Only what it is not says nothing of what to take.
  expect(bodyOf(draftOf({ ...body, when: [{ field: 'paid', not: true }] }))).toBeUndefined()
})

it('says how many pages nobody looked at, and looks only when asked', () => {
  const ask = vi.fn()
  const seen = { matches: 0, total: 40, unread: 0, perDay: [], days: 30, items: [], unseen: 34 }
  const preview = { seen, ask, asking: false, problem: undefined }
  const { rerender } = render(<Trial words={en} body={body} preview={preview} />)
  expect(screen.getByText(en.rulePaid.waiting(34))).toBeTruthy()
  expect(ask).not.toHaveBeenCalled()
  fireEvent.click(screen.getByRole('button', { name: en.ruleAsk(10) }))
  expect(ask).toHaveBeenCalledOnce()
  rerender(<Trial words={en} body={body} preview={{ ...preview, seen: { ...seen, matches: 3, unseen: undefined } }} />)
  expect(screen.queryByRole('button')).toBeNull()
})
