import type { Meta, StoryObj } from '@storybook/react-vite'
import type { Item } from '../api'
import { it as words } from '../i18n/words'
import { WholeText } from '../reader/WholeText'
import { CopyView } from './CopySection'

const meta: Meta = { title: 'Settings/On this device' }
export default meta

const nothing = () => {}
const copy = { on: true, can: true, working: false, articles: 214, bytes: 40_265_318 }

// With articles on the device, still copying, switched off, and where the browser cannot keep any.
export const OnThisDevice: StoryObj = {
  render: () => (
    <main className="mx-auto max-w-[49rem] space-y-8 bg-canvas p-4">
      <CopyView words={words} copy={copy} onTurn={nothing} />
      <CopyView words={words} copy={{ ...copy, articles: 30, working: true }} onTurn={nothing} />
      <CopyView words={words} copy={{ ...copy, on: false }} onTurn={nothing} />
      <CopyView words={words} copy={{ ...copy, can: false }} onTurn={nothing} />
    </main>
  ),
}

// The end of a cut article on the public demo, which reads no page.
export const CutOnTheDemo: StoryObj = {
  render: () => (
    <article className="max-w-[38rem] bg-surface px-5 pb-10">
      <WholeText words={words} item={{ id: 1, url: 'https://a.test/1', page: 'demo' } as Item} />
    </article>
  ),
}
