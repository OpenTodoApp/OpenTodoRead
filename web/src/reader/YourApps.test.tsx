import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, expect, it } from 'vitest'
import { en } from '../i18n/words'
import { YourApps } from './YourApps'

afterEach(cleanup)

const links = () => screen.queryAllByRole('link').map((a) => a.getAttribute('aria-label'))

it('is not there without another app, or with only one this version does not know', () => {
  const ui = render(<YourApps words={en} apps={[]} />)
  expect(ui.container.innerHTML).toBe('')
  ui.rerender(<YourApps words={en} apps={[{ app: 'people', url: 'https://people.test' }]} />)
  expect(ui.container.innerHTML).toBe('')
})

it('says the host when the same app is there twice', () => {
  render(
    <YourApps
      words={en}
      apps={[
        { app: 'opentodo', url: 'https://todo.test' },
        { app: 'family', url: 'https://home.test' },
        { app: 'family', url: 'https://cabin.test:8443/f' },
        { app: 'read', url: 'https://other.test' },
        { app: 'wall', url: 'https://wall.test' },
      ]}
    />,
  )
  expect(links()).toEqual([
    'OpenTodo',
    'OpenTodo Family (home.test)',
    'OpenTodo Family (cabin.test:8443)',
    'OpenTodo Read',
    'OpenTodo Wall',
  ])
  expect(screen.getAllByRole('link')[0].getAttribute('referrerpolicy')).toBe('no-referrer')
})
