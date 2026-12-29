import type { Meta, StoryObj } from '@storybook/react-vite'
import { it as words } from '../i18n/words'
import { KeySheet } from './KeySheet'
import type { Scope } from './shortcuts'

// What ? opens, from a list and from an article: the keys of the screen come first.
const meta: Meta = { title: 'Reader/Keys', parameters: { layout: 'fullscreen' } }
export default meta

const sheet = (here: Scope) => (
  <div className="h-dvh bg-canvas">
    <KeySheet words={words} here={here} onChange={() => {}} onClose={() => {}} />
  </div>
)

export const FromAList: StoryObj = { render: () => sheet('list') }
export const FromAnArticle: StoryObj = { render: () => sheet('article') }
