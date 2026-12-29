import { act, renderHook } from '@testing-library/react'
import { expect, it } from 'vitest'
import { useSelection } from './useSelection'

const order = [1, 2, 3, 4, 5]

it('chooses one, lets it go, and chooses all those between two', () => {
  const { result } = renderHook(() => useSelection('list'))
  const chosen = () => [...result.current.ids]
  act(() => result.current.press(1, order))
  expect(result.current.on).toBe(false)
  act(() => result.current.start(4))
  expect(chosen()).toEqual([4])
  act(() => result.current.press(2, order, true))
  expect(chosen().sort()).toEqual([2, 3, 4])
  act(() => result.current.press(3, order))
  expect(chosen().sort()).toEqual([2, 4])
  act(() => result.current.add([4, 90]))
  expect(chosen().sort()).toEqual([2, 4, 90])
  // The last one pressed is no longer in the list: this one alone is chosen.
  act(() => result.current.press(5, [5, 6], true))
  expect(result.current.ids.has(5) && !result.current.ids.has(6)).toBe(true)
  act(() => result.current.end())
  expect(result.current.on).toBe(false)
})

it('ends when the list is another, also after coming back', () => {
  const { result, rerender } = renderHook(({ of }) => useSelection(of), { initialProps: { of: 'a' } })
  act(() => result.current.start(1))
  rerender({ of: 'b' })
  expect(result.current.on).toBe(false)
  rerender({ of: 'a' })
  expect(result.current.on).toBe(false)
})
