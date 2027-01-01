import type { Meta, StoryObj } from '@storybook/react-vite'
import { it as words } from '../i18n/words'
import { barCommands } from '../reader/barCommands'
import { CommandBar } from './CommandBar'

// What ⌘K opens: what is always at hand, then what answers the words typed.
const meta: Meta = { title: 'Reader/Command bar', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const commands = barCommands({
  words,
  demo: false,
  sources: [
    { id: '1', name: '', title: 'Il Post', url: 'https://example.com/post' },
    { id: '2', name: '', title: 'The Go Blog', url: 'https://example.com/go' },
    { id: '3', name: '', title: 'Notizie dal cielo', url: 'https://example.com/sky' },
  ],
  folders: ['Notizie', 'Tecnologia'],
  labels: [{ label: 'Go' }, { label: 'Notizie lunghe' }],
  watchers: [{ id: '1', name: 'Notizie sotto i 5 minuti', words: 'minuti:<5', notify: false, new: 0 }],
  onHome: nothing,
  onTab: nothing,
  onPage: nothing,
  onPlace: nothing,
  onSettings: nothing,
  onAdd: nothing,
  onSave: nothing,
  onNewWatcher: nothing,
  onNewCollection: nothing,
  onKeys: nothing,
})

const bar = (start?: string) => (
  <div className="h-dvh bg-canvas">
    <CommandBar words={words} commands={commands} start={start} onClose={nothing} />
  </div>
)

export const AtHand: StoryObj = { render: () => bar() }
export const Typed: StoryObj = { render: () => bar('noti') }
export const NothingFound: StoryObj = { render: () => bar('maratona di Trieste') }
