import { cleanup, render } from '@testing-library/react'
import { afterEach, expect, it } from 'vitest'
import type { Item } from '../api'
import { en } from '../i18n/words'
import { items } from '../proposals/api-fixtures'
import type { State } from './player'
import { PlayerBar } from './PlayerBar'
import { still } from './still'

afterEach(cleanup)
const item: Item = { ...items[0], enclosureUrl: 'https://voci.example/12.mp3', enclosureType: 'audio/mpeg' }
const bar = (state: State) => {
  const now = { item, state, at: 10, length: 100 }
  return <PlayerBar words={en} player={still(now)} now={now} speed={1} onOpen={() => {}} />
}
const pill = () => document.querySelectorAll<HTMLElement>('[data-player-bar]')[1]

it('stays out of an article until it is played, then leaves with its bar when it is paused', () => {
  const { rerender } = render(bar('paused'))
  expect(pill().className).toContain('group-has-data-reading/app:hidden')
  rerender(bar('playing'))
  expect(pill().className).not.toContain('group-has-data-reading/app:hidden')
  expect(pill().className).not.toContain('group-has-data-away/app:opacity-0')
  rerender(bar('paused'))
  expect(pill().className).toContain('group-has-data-away/app:opacity-0')
})
