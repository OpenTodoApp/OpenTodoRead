import type { Meta, StoryObj } from '@storybook/react-vite'
import { it as words } from '../i18n/words'
import { Keyboard } from './Keyboard'

// Settings › Keyboard: every shortcut with its keys, one to add and each to take away.
const meta: Meta = { title: 'Settings/Keyboard', parameters: { layout: 'fullscreen' } }
export default meta

const me = { id: 'p1', email: 'ada@example.com', name: 'Ada', picture: '' }

export const Page: StoryObj = {
  render: () => (
    <main className="mx-auto min-h-dvh max-w-[49rem] space-y-8 bg-canvas px-4 py-6">
      <Keyboard words={words} me={me as never} demo={false} onNote={() => {}} onFail={() => {}} />
    </main>
  ),
}
