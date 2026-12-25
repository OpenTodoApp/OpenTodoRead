import type { Meta, StoryObj } from '@storybook/react-vite'
import type { Mail } from '../api'
import { en, it as words } from '../i18n/words'
import { NOW } from '../proposals/api-fixtures'
import { AddSource } from './AddSource'

// Newsletters from the mailbox, as "Chi ti scrive", the design the maintainer chose (Proposals/mail, A).
const meta: Meta = { title: 'Sources/Newsletter', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const ago = (d: number) => new Date(NOW - d * 86_400_000).toISOString()
const folders = ['Notizie', 'Tecnologia', 'Newsletter']

const connected: Mail = {
  connected: true,
  address: 'nome@fastmail.com',
  host: 'imap.fastmail.com:993',
  login: 'nome@fastmail.com',
  folder: 'INBOX',
  mode: 'senders',
  checkedAt: ago(0),
  addresses: [],
  senders: [
    {
      address: 'email@stratechery.com',
      name: 'Stratechery',
      perWeek: 4,
      lastSubject: 'Il nuovo accordo tra Apple e Google',
      lastAt: ago(1),
      following: false,
      dismissed: false,
    },
    {
      address: 'charlie@ilpost.it',
      name: 'Il Post · Charlie',
      perWeek: 1,
      lastSubject: 'I giornali e l’intelligenza artificiale, un anno dopo',
      lastAt: ago(3),
      following: false,
      dismissed: false,
    },
    {
      address: 'pragmaticengineer@substack.com',
      name: 'Pragmatic Engineer',
      perWeek: 2,
      lastSubject: 'Come si lavora dentro un team di 5 persone',
      lastAt: ago(2),
      following: false,
      dismissed: false,
    },
    {
      address: 'go@cooperpress.com',
      name: 'Golang Weekly',
      perWeek: 1,
      lastSubject: 'Go 1.26 è uscito',
      lastAt: ago(4),
      following: true,
      sourceId: 'golang',
      dismissed: false,
    },
  ],
}

const add = { words, folders, onClose: nothing, onAdded: nothing, tab: 'mail' as const }

export const Connect: StoryObj = {
  name: 'Collega la posta',
  render: () => <AddSource {...add} mail={{ connected: false, addresses: [], senders: [] }} />,
}
export const Senders: StoryObj = {
  name: 'Scegli chi leggere',
  render: () => <AddSource {...add} mail={connected} />,
}
export const NoneYet: StoryObj = {
  name: 'Nessuna newsletter',
  render: () => <AddSource {...add} mail={{ ...connected, senders: [] }} />,
}
// The addresses whose letters come in by themselves.
export const Addresses: StoryObj = {
  name: 'Addresses for Read',
  render: () => (
    <AddSource
      {...add}
      words={en}
      folders={['News', 'Newsletter']}
      mail={{
        ...connected,
        address: 'ada@example.com',
        host: 'imap.example.com:993',
        login: 'ada@example.com',
        addresses: [
          { address: 'ada+news@example.com', for: 'newsletters' },
          { address: 'ada+reading@example.com', for: 'later' },
        ],
        senders: [
          {
            address: 'hello@harbour.example',
            name: 'Harbour Weekly',
            perWeek: 1,
            lastSubject: 'Five small ports worth a detour',
            lastAt: ago(1),
            following: true,
            sourceId: 'harbour',
            dismissed: false,
          },
          {
            address: 'letters@kitchen.example',
            name: 'The Slow Kitchen',
            perWeek: 2,
            lastSubject: 'Bread for people who forget about bread',
            lastAt: ago(2),
            following: false,
            dismissed: false,
          },
        ],
      }}
    />
  ),
}
export const Demo: StoryObj = {
  name: 'Sul demo',
  render: () => <AddSource {...add} demo mail={{ connected: false, addresses: [], senders: [] }} />,
}
