import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState, type ReactNode } from 'react'
import { it as words } from '../i18n/words'
import { Button, Select, SettingRow, SettingsSection } from '../ui'
import { api } from '../api'
import { ru } from '../i18n/ru'
import { uk } from '../i18n/uk'
import { About as AboutPage } from './About'
import { Account as AccountPage } from './Account'
import { Muted as MutedSection } from './Muted'
import { Analysis } from './AI'
import { Listening as ListeningPage } from './Listening'
import { Home as HomePage, SettingsList } from './SettingsView'
import { Tokens as TokensPage } from './Tokens'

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
        <SettingsSection title={words.readingSection} description={words.readingHint}>
          <Analysis
            icon="users"
            label={words.tagNew}
            line={words.tagLine}
            samples={words.tagSamples}
            checked={tag}
            disabled={false}
            onChange={setTag}
          />
          <Analysis
            icon="tag"
            label={words.collectNew}
            line={words.collectLine}
            samples={words.collectSamples}
            checked={false}
            disabled={false}
            onChange={() => {}}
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

// The home of the settings, beside their list on a wide screen.
export const Home: StoryObj = {
  render: () => (
    <div className="min-h-dvh bg-canvas px-4 py-6">
      <main className="mx-auto max-w-[59rem]">
        <HomePage words={words} demo={false} />
      </main>
    </div>
  ),
}

const props = {
  words,
  me: { name: 'Anna', email: 'anna@example.com' },
  demo: false,
  onNote: () => {},
  onFail: () => {},
}
const page = (title: string, children: ReactNode) => (
  <div className="min-h-dvh bg-canvas px-4 py-6">
    <main className="mx-auto max-w-[45rem] space-y-8">
      <h1 className="text-h1 text-strong">{title}</h1>
      {children}
    </main>
  </div>
)

// What writes podcasts is set up; the voice for articles is off, and says what it would give.
export const Listening: StoryObj = {
  beforeEach: () => {
    const was = api.sound
    api.sound = () =>
      Promise.resolve({
        write: { ready: true, model: 'whisper-large-v3', host: 'casa', url: 'http://casa:8000/v1' },
        speak: { ready: false },
      })
    return () => {
      api.sound = was
    }
  },
  render: () => page(words.listening, <ListeningPage {...props} />),
}

// What can be connected, and what is.
export const Tokens: StoryObj = {
  beforeEach: () => {
    const was = api.tokens
    api.tokens = () =>
      Promise.resolve({
        tokens: [
          { id: 't1', name: 'Claude', created: '2026-12-02T10:00:00Z', used: '2026-12-20T10:00:00Z' },
          { id: 't2', name: 'NewsFlash', created: '2026-12-10T10:00:00Z', app: true },
        ],
      })
    return () => {
      api.tokens = was
    }
  },
  render: () => page(words.tokens, <TokensPage {...props} />),
}

/** Chooses one of the kinds and makes its token, with a made-up secret. */
const connected = (name: string): StoryObj => ({
  beforeEach: () => {
    const was = { tokens: api.tokens, addToken: api.addToken }
    api.tokens = () => Promise.resolve({ tokens: [] })
    api.addToken = (name) =>
      Promise.resolve({ token: { id: 't1', name, created: '2026-12-26T10:00:00Z' }, secret: 'otr_an-example-token' })
    return () => {
      Object.assign(api, was)
    }
  },
  render: () => page(words.tokens, <TokensPage {...props} />),
  play: async ({ canvas, userEvent }) => {
    await userEvent.click(await canvas.findByText(name))
    await userEvent.click(await canvas.findByRole('button', { name: words.connectIt }))
    await canvas.findByText(words.tokenOnce)
  },
})
export const TokensClaude = connected(words.connect.claude.name)
export const TokensClaudeCode = connected(words.connect.claudeCode.name)

// The account in Ukrainian, with the choice of the language.
export const Ukrainian: StoryObj = {
  render: () => page(uk.account, <AccountPage {...props} words={uk} onMe={() => {}} onOut={() => {}} />),
}

// The same in Russian.
export const Russian: StoryObj = {
  render: () => page(ru.account, <AccountPage {...props} words={ru} onMe={() => {}} onOut={() => {}} />),
}
