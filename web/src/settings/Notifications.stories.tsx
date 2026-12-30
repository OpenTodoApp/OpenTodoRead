import type { Meta, StoryObj } from '@storybook/react-vite'
import type { Device } from '../api'
import { it as words } from '../i18n/words'
import { sources, watchers } from '../proposals/api-fixtures'
import { NotificationsView } from './Notifications'

const meta: Meta = { title: 'Settings/Notifications' }
export default meta

const nothing = () => {}
const here: Device = { id: 'd1', name: 'Mac', allowedAt: '2026-12-20T09:00:00Z', here: true }
const phone: Device = {
  id: 'd2',
  name: 'iPhone',
  allowedAt: '2026-12-20T09:00:00Z',
  sentAt: '2026-12-22T09:00:00Z',
}
const notifying = sources.map((s, i) => ({ ...s, notify: i < 2 }))
const on = { onTurn: nothing, onTry: nothing, onRemove: nothing, onWatcher: nothing, onSource: nothing }

// This device allowed, with another: the test, the watchers and the other device, whose last one did not go through.
export const Allowed: StoryObj = {
  render: () => (
    <main className="mx-auto max-w-[49rem] space-y-8 bg-canvas p-4">
      <NotificationsView
        words={words}
        devices={[here, { ...phone, problem: '429' }]}
        here={here}
        hurdle={null}
        watchers={watchers}
        sources={notifying}
        {...on}
      />
    </main>
  ),
}

// A test the service took and the browser never got.
export const Lost: StoryObj = {
  render: () => (
    <main className="mx-auto max-w-[49rem] space-y-8 bg-canvas p-4">
      <NotificationsView
        words={words}
        devices={[here]}
        here={here}
        hurdle={null}
        watchers={watchers}
        sources={notifying}
        tried="lost"
        {...on}
      />
    </main>
  ),
}

// Before anything: off, with no watcher to turn on.
export const Off: StoryObj = {
  render: () => (
    <main className="mx-auto max-w-[49rem] space-y-8 bg-canvas p-4">
      <NotificationsView words={words} devices={[]} hurdle={null} watchers={[]} sources={sources} {...on} />
    </main>
  ),
}

// An iPhone where Read is not on the home screen yet.
export const OnAnIPhone: StoryObj = {
  render: () => (
    <main className="mx-auto max-w-[49rem] space-y-8 bg-canvas p-4">
      <NotificationsView
        words={words}
        devices={[phone]}
        hurdle="install"
        watchers={watchers}
        sources={notifying}
        {...on}
      />
    </main>
  ),
}

// In the iPhone app, which asks the server by itself.
export const InTheApp: StoryObj = {
  render: () => (
    <main className="mx-auto max-w-[49rem] space-y-8 bg-canvas p-4">
      <NotificationsView
        words={words}
        devices={[{ ...phone, here: true }]}
        here={{ ...phone, here: true }}
        hurdle={null}
        watchers={watchers}
        sources={notifying}
        asks="iphone"
        tried="arrived"
        {...on}
      />
    </main>
  ),
}
