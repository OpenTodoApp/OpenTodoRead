import { cleanup, render, screen, within } from '@testing-library/react'
import type { ReactElement } from 'react'
import { afterEach, describe, expect, it } from 'vitest'
import { it as words } from '../i18n/words'
import { items, today } from '../proposals/api-fixtures'
import { lead } from './plain'
import { TodayOver, TodayThin } from './Reader.stories'

afterEach(cleanup)
const show = (story: { render?: unknown }) => render((story.render as () => ReactElement)())
const before = (a: Element, b: Element) => !!(a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING)

describe('Today', () => {
  it('goes on with what waits on a day that brought little, and then ends', () => {
    show(TodayThin)
    const large = screen.getByRole('button', { name: words.readThis }).closest('article')!
    expect(within(large).getByText(today.picks[0].title)).toBeTruthy()
    const waits = screen.getByRole('heading', { name: words.library.tabs.toread })
    expect(within(waits.closest('section')!).getByText(items[2].title)).toBeTruthy()
    expect(before(waits, screen.getByRole('heading', { name: words.thatsAll }))).toBe(true)
  })

  it('has its end as its title once everything is read, and what was read under it', () => {
    show(TodayOver)
    const end = screen.getByRole('heading', { level: 1, name: words.thatsAll })
    expect(before(end, screen.getByRole('list', { name: words.readToday }))).toBe(true)
    expect(screen.queryByRole('heading', { name: words.library.tabs.toread })).toBeNull()
  })
})

describe('the first words of an article', () => {
  it.each([
    'This issue is sponsored by Acme. Try it free.',
    'Offerto da Acme: provalo.',
    'Выпуск выходит при поддержке Acme.',
  ])('are none when a sponsor has them: %s', (text) => expect(lead(text)).toBe(''))
  it('are its own otherwise', () =>
    expect(lead('<p>The council published its plan.</p>')).toBe('The council published its plan.'))
})
