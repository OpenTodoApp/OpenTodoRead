import type { Meta, StoryObj } from '@storybook/react-vite'
import type { PageList, Preview } from '../api'
import { it as words } from '../i18n/words'
import { NOW } from '../proposals/api-fixtures'
import { Dialog } from '../reader/Dialog'
import { AddSource } from './AddSource'
import { found, listed, starters } from './fixtures'
import { Follows as FollowsPicker } from './Follows'

// A page without a feed: what Read would follow of it, and the other parts to choose from.
const meta: Meta = { title: 'Sources/Senza feed', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const site = 'https://acquario.example'
const part = (list: string, count: number, perDay: number, titles: string[]): PageList => ({
  list,
  count,
  perDay,
  articles: titles.map((title, i) => ({
    title,
    url: `${site}/${list.length}/${i}`,
    published: perDay ? new Date(NOW - i * 3 * 86_400_000).toISOString() : undefined,
  })),
})
const lists = [
  part('main h3 > a', 24, 0.3, [
    'Riapre la vasca delle meduse dopo sei mesi di lavori',
    'Come si contano i delfini senza vederli',
    'Le tartarughe curate quest’anno sono 41',
    'Orari delle feste',
  ]),
  part('li > a.scheda', 9, 0, ['Pesci tropicali', 'Squali', 'Mangrovie', 'Costa ligure']),
]
const preview: Preview = {
  url: `${site}/notizie`,
  title: 'Notizie dall’acquario',
  siteUrl: `${site}/notizie`,
  following: false,
  perDay: 0.3,
  minutes: 0,
  articles: lists[0]!.articles,
  alike: [],
  cites: [],
  list: lists[0]!.list,
  lists,
}

export const Page: StoryObj = {
  render: () => (
    <AddSource
      words={words}
      folders={['Scienza']}
      address={preview.url}
      seen={preview}
      onClose={nothing}
      onAdded={nothing}
    />
  ),
}

const shop: Preview = {
  url: 'https://luce.example/lampade/ottone',
  title: 'Lampada da tavolo in ottone',
  siteUrl: 'https://luce.example/lampade/ottone',
  following: false,
  perDay: 0,
  minutes: 0,
  articles: [],
  alike: [],
  cites: [],
  watch: 'p.stock',
  parts: [
    { watch: 'p.stock', text: 'Esaurito' },
    { watch: 'price', text: '€49' },
    {
      watch: 'page',
      text: 'Lampada da tavolo in ottone\n€49\nEsaurito\nOttone spazzolato, paralume di lino, alta 42 centimetri.\nSpedizione in tre giorni',
    },
  ],
}

/** A page watched for what changes in it: its price, a piece of it or all of it. */
export const Watch: StoryObj = {
  render: () => (
    <AddSource
      words={words}
      folders={['Casa']}
      watching
      address={shop.url}
      seen={shop}
      onClose={nothing}
      onAdded={nothing}
    />
  ),
}

/** A site that asks for a name and a password, here over plain http. */
export const Password: StoryObj = {
  render: () => (
    <AddSource
      words={words}
      folders={['Scienza']}
      address="http://cantiere.example/feed.xml"
      asks
      onClose={nothing}
      onAdded={nothing}
    />
  ),
}

/** The card of a page followed already opens the same, to choose another part. */
export const Again: StoryObj = {
  render: () => (
    <AddSource
      words={words}
      folders={['Scienza']}
      again
      address={preview.url}
      seen={{ ...preview, following: true, followed: preview.list }}
      onClose={nothing}
      onAdded={nothing}
    />
  ),
}

/** The accounts that somebody follows on Mastodon, to follow the ones worth reading. */
export const Follows: StoryObj = {
  render: () => (
    <Dialog title={words.addSource} onClose={nothing} words={words}>
      <FollowsPicker
        words={words}
        account="https://mare.example/@ada.rss"
        network="Mastodon"
        name="Ada"
        folders={['Scienza']}
        seen={{
          network: 'Mastodon',
          people: ['Bruno Marea', 'Carla Scogli', 'Osservatorio delle meduse', 'Dario Lanterna'].map((name, i) => {
            const at = name.toLowerCase().replaceAll(' ', '.')
            return {
              name,
              handle: `@${at}@mare.example`,
              url: `https://mare.example/@${at}.rss`,
              siteUrl: `https://mare.example/@${at}`,
              following: i === 1,
            }
          }),
          left: 2,
          more: false,
        }}
        onBack={nothing}
        onFollowed={nothing}
      />
    </Dialog>
  ),
}

const add = (more: object) => (
  <AddSource
    words={words}
    folders={['Mare', 'Scienza']}
    subjects={starters}
    onSubject={nothing}
    onClose={nothing}
    onAdded={nothing}
    {...more}
  />
)

/** Before anything is written: one field, a file, or a selection to start from. */
export const Empty: StoryObj = { render: () => add({}) }

/** The sources of a selection: a few ticked, those followed already said so. */
export const Subject: StoryObj = { render: () => add({ subject: starters[1] }) }

/** A message with several links while they are looked at, and once all are. */
export const Several: StoryObj = { render: () => add({ many: { rows: found, total: 12 } }) }
export const SeveralDone: StoryObj = { render: () => add({ many: { rows: found, total: found.length, left: 7 } }) }

/** The OPML file of another reader, in its folders. */
export const FromFile: StoryObj = {
  render: () => add({ many: { rows: listed, total: listed.length, listed: true } }),
}

/** A feed that gives no articles right now can be followed all the same. */
export const Waiting: StoryObj = {
  render: () =>
    add({ address: preview.url, seen: { ...preview, list: undefined, lists: [], articles: [], waiting: true } }),
}
