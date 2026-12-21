import { describe, expect, it } from 'vitest'
import { sharedFrom } from './ShareSheet'

describe('sharedFrom', () => {
  it('reads a page shared by its url and title', () => {
    expect(sharedFrom('/share', '?title=Le+api&url=https%3A%2F%2Fwww.ilpost.it%2Fapi')).toEqual({
      title: 'Le api',
      url: 'https://www.ilpost.it/api',
    })
  })
  it('finds the link inside the text, as Android apps send it', () => {
    expect(sharedFrom('/share', '?text=Guarda+questo+https%3A%2F%2Fgo.dev%2Fblog')).toEqual({
      title: 'Guarda questo',
      url: 'https://go.dev/blog',
    })
  })
  it('is nothing anywhere else, or with nothing in it', () => {
    expect(sharedFrom('/', '?url=https%3A%2F%2Fgo.dev')).toBeNull()
    expect(sharedFrom('/share', '')).toBeNull()
    expect(sharedFrom('/share', '?url=javascript%3Aalert(1)')).toBeNull()
  })
})
