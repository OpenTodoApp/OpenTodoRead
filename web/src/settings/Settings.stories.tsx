import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import { it as words } from '../i18n/words'
import { Button, Select, SettingRow, SettingsSection, Switch } from '../ui'
import { api } from '../api'
import { About as AboutPage } from './About'
import { Muted as MutedSection } from './Muted'
import { SettingsList } from './SettingsView'

// The settings as OpenTodo's: the section list, and a page of flat sections with rows between hairlines.
const meta: Meta = { title: 'Settings/Page', parameters: { layout: 'fullscreen' } }
export default meta

export const List: StoryObj = {
  render: () => (
    <div className="min-h-dvh bg-canvas px-4 py-6">
      <div className="mx-auto max-w-[45rem]">
        <SettingsList words={words} demo={false} version="0.4.0" />
      </div>
    </div>
  ),
}

function Sections() {
  const [tag, setTag] = useState(true)
  return (
    <div className="min-h-dvh bg-canvas lg:grid lg:grid-cols-[16rem_minmax(0,1fr)]">
      <aside className="hidden border-e border-soft py-5 ps-6 pe-4 lg:block">
        <SettingsList words={words} demo={false} version="0.4.0" current="ai" compact />
      </aside>
      <main className="min-w-0 space-y-8 px-4 pt-6 pb-16 lg:max-w-[49rem] lg:ps-8">
        <div>
          <h1 className="text-h1 text-strong">{words.ai}</h1>
          <p className="mt-2 text-body text-muted">{words.aiLine}</p>
        </div>
        <SettingsSection title={words.modelSection} description={words.aiBody}>
          <SettingRow
            label={words.provider}
            control={
              <Select aria-label={words.provider} defaultValue="ollama">
                <option value="anthropic">Anthropic</option>
                <option value="ollama">Ollama</option>
              </Select>
            }
          />
          <SettingRow
            label={words.model}
            control={<input aria-label={words.model} className="ui-input" defaultValue="llama3.2" />}
          />
        </SettingsSection>
        <SettingsSection title={words.readingSection}>
          <SettingRow
            label={words.tagNew}
            control={<Switch checked={tag} onChange={setTag} label={words.tagNew} hideLabel />}
            inline
          />
        </SettingsSection>
        <SettingsSection title={words.session}>
          <SettingRow
            label={words.signOut}
            description={words.signOutLine}
            control={<Button size="sm">{words.signOut}</Button>}
            inline
          />
        </SettingsSection>
      </main>
    </div>
  )
}

export const Page: StoryObj = { render: () => <Sections /> }

// What is muted, in Settings › Rules: until when, how much it hides, and ending it.
export const Muted: StoryObj = {
  beforeEach: () => {
    const was = api.mutes
    api.mutes = () =>
      Promise.resolve({
        mutes: [
          { id: 'm1', words: 'elezioni', until: '2030-01-08T10:00:00Z', hidden: 14 },
          { id: 'm2', words: 'titolo:"black friday" -recensione', hidden: 1 },
        ],
      })
    return () => {
      api.mutes = was
    }
  },
  render: () => (
    <div className="min-h-dvh bg-canvas px-4 py-6">
      <main className="mx-auto max-w-[45rem]">
        <MutedSection words={words} onNote={() => {}} onFail={() => {}} />
      </main>
    </div>
  ),
}

export const About: StoryObj = {
  render: () => (
    <div className="min-h-dvh bg-canvas px-4 py-6">
      <main className="mx-auto max-w-[45rem] space-y-8">
        <h1 className="text-h1 text-strong">{words.aboutApp}</h1>
        <AboutPage words={words} version="0.4.0" />
      </main>
    </div>
  ),
}
