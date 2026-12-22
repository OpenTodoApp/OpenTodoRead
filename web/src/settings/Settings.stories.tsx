import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import { it as words, uk } from '../i18n/words'
import { Button, Select, SettingRow, SettingsSection, Switch } from '../ui'
import { About as AboutPage } from './About'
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

export const UkrainianLanguage: StoryObj = {
  render: () => (
    <main className="min-h-dvh mx-auto max-w-[45rem] bg-canvas px-4 py-6">
      <SettingsSection title={uk.profile}>
        <SettingRow
          label={uk.interfaceLanguage}
          control={
            <Select aria-label={uk.interfaceLanguage} defaultValue="uk">
              <option value="device">{uk.deviceLanguage}</option>
              <option value="en">English</option>
              <option value="it">Italiano</option>
              <option value="uk">Українська</option>
            </Select>
          }
        />
      </SettingsSection>
    </main>
  ),
}
