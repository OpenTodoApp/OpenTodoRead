import type { Meta, StoryObj } from '@storybook/react-vite'
import { Gate } from './Gate'
import { it as words } from './i18n/words'

// Who is not signed in sees this.
const meta: Meta = { title: 'Gate', parameters: { layout: 'fullscreen' } }
export default meta

const shown = (only: boolean): StoryObj => ({
  render: () => (
    <Gate
      words={words}
      status={{ version: '1', demo: false, setup: false, sso: { name: 'Authentik', only } }}
      onIn={() => {}}
    />
  ),
})

export const Demo: StoryObj = {
  render: () => <Gate words={words} status={{ version: '1', demo: true, setup: false }} onIn={() => {}} />,
}

export const Provider = shown(false)

export const OnlyTheProvider = shown(true)
