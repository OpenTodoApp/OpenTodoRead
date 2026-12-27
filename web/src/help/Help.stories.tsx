import type { Meta, StoryObj } from '@storybook/react-vite'
import { it as words } from '../i18n/words'
import HelpPanel from './HelpPanel'

// The guide beside a screen, opened by the question mark after its title.
const meta: Meta = { title: 'Help/Guida', parameters: { layout: 'fullscreen' } }
export default meta

export const Page: StoryObj = {
  name: 'Una pagina',
  render: () => (
    <main className="min-h-dvh bg-canvas">
      <HelpPanel words={words} page="library" onClose={() => {}} />
    </main>
  ),
}
