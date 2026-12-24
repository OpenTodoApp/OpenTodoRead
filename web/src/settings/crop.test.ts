import { describe, expect, it } from 'vitest'
import { CENTRE, square, within } from './crop'

describe('cropping a photo', () => {
  const wide = { width: 400, height: 200 }
  it('starts from the largest square in the middle', () => {
    expect(square(wide, within(wide, CENTRE))).toEqual({ left: 100, top: 0, side: 200 })
  })
  it('never leaves the photo', () => {
    expect(square(wide, within(wide, { zoom: 1, x: 0, y: 5 }))).toEqual({ left: 0, top: 0, side: 200 })
    expect(square(wide, within(wide, { zoom: 2, x: 1, y: 1 }))).toEqual({ left: 300, top: 100, side: 100 })
    expect(within(wide, { zoom: 0.1, x: 0.5, y: 0.5 }).zoom).toBe(1)
    expect(within(wide, { zoom: 90, x: 0.5, y: 0.5 }).zoom).toBe(4)
  })
})
