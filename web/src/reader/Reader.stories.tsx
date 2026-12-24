import type { Meta, StoryObj } from '@storybook/react-vite'
import type { CSSProperties } from 'react'
import { it as words } from '../i18n/words'
import {
  article,
  edition,
  items,
  labels,
  NOW,
  similar,
  sources,
  talked,
  today,
  watchers,
} from '../proposals/api-fixtures'
import { AnswerPanel } from './AnswerPanel'
import { ArticleView } from './ArticleView'
import { CardSheet } from './CardSheet'
import { Day } from './Day'
import { DropPanel } from './DropPanel'
import { EditionView } from './EditionView'
import { FirstSource } from './FirstSource'
import { Five as FivePage } from './Five'
import { ItemRow, type Decide } from './ItemRow'
import { Keys } from './Keys'
import { ListHeader } from './ListHeader'
import { EmptyList } from './ListNotes'
import { MarkAllDialog } from './MarkAllDialog'
import { Pause } from './pace'
import { reasonsOf } from './reasons'
import { Pills } from './Pills'
import { Sidebar as AppSidebar, SidebarEdge } from './Sidebar'
import { ShareSheet } from './ShareSheet'
import { TabBar } from './TabBar'
import { api, type Item, type LabelFeed, type SoundWork } from '../api'
import { still } from '../player/still'
import { PlayerContext } from '../player/usePlayer'
import { ShareFeed } from './ShareFeed'
import { MuteDialog } from './MuteDialog'
import { textScale } from './textLook'
import { TextLookPanel } from './TextLookMenu'
import { WatcherDialog } from './WatcherDialog'
import { WholeText } from './WholeText'
import { MakeSpeech, WriteSaid } from './SoundWork'

// The reader as "Quiete", the design the maintainer chose (Proposals/Reader look, C), piece by piece.
const meta: Meta = { title: 'Reader/Quiete', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}

export const List: StoryObj = {
  render: () => (
    <section className="w-full max-w-[400px]">
      <ListHeader
        help="deciding"
        words={words}
        title={words.tabToday}
        count={30}
        typed=""
        canAsk
        asking={false}
        onTyped={nothing}
        onAsk={nothing}
        onMenu={nothing}
        onMarkAll={nothing}
      >
        <Pills place={{ show: 'unread' }} talked={talked} words={words} onPlace={nothing} />
      </ListHeader>
      <ul className="px-2 pb-4">
        {items.map((it, i) => (
          <ItemRow
            key={it.id}
            item={i === 0 ? { ...it, said: true } : i === 2 ? { ...it, said: false } : it}
            words={words}
            lang="it"
            active={i === 1}
            now={NOW}
            onOpen={nothing}
            onCorrect={nothing}
          />
        ))}
      </ul>
    </section>
  ),
}

// On a phone (Proposals/mobile, A · Come OpenTodo): Everything with its pills, two rows of chrome at most, and the tab
// bar at the bottom with the round button that asks or searches. The bar shows only below 1024 px.
export const PhoneEverything: StoryObj = {
  render: () => (
    <div className="min-h-dvh bg-canvas pb-28">
      <section className="w-full max-w-[400px]">
        <ListHeader
          help="deciding"
          words={words}
          title={words.everything}
          count={0}
          typed=""
          canAsk
          asking={false}
          onTyped={nothing}
          onAsk={nothing}
          onMenu={nothing}
          order={{ oldest: true, onTurn: nothing }}
          phone={{ search: false }}
        >
          <Pills place={{ show: 'all' }} talked={talked} words={words} onPlace={nothing} />
        </ListHeader>
        <ul className="px-2 pb-4">
          {items.slice(0, 4).map((it) => (
            <ItemRow
              key={it.id}
              item={it}
              words={words}
              lang="it"
              active={false}
              now={NOW}
              onOpen={nothing}
              onCorrect={nothing}
            />
          ))}
        </ul>
      </section>
      <TabBar words={words} current="all" onTab={nothing} onAsk={nothing} />
    </div>
  ),
}

// A watcher (Proposals/watchers, A): what it found, newest first, and the gear that edits it.
export const Watcher: StoryObj = {
  render: () => (
    <section className="w-full max-w-[400px]">
      <ListHeader
        help="deciding"
        words={words}
        title={watchers[0].name}
        count={0}
        typed=""
        canAsk={false}
        asking={false}
        onTyped={nothing}
        onAsk={nothing}
        onMenu={nothing}
        order={{ oldest: false, onTurn: nothing }}
        onEdit={{ label: words.editWatcher, run: nothing }}
      >
        {null}
      </ListHeader>
      <ul className="px-2 pb-4">
        {items.slice(0, 4).map((it) => (
          <ItemRow key={it.id} item={it} words={words} lang="it" active={false} now={NOW} onOpen={nothing} />
        ))}
      </ul>
    </section>
  ),
}

// A search becomes a watcher: "Osserva" keeps the words.
export const Watch: StoryObj = {
  render: () => (
    <section className="w-full max-w-[400px]">
      <ListHeader
        help="deciding"
        words={words}
        title={words.everything}
        count={0}
        typed="sqlite-vec"
        canAsk
        asking={false}
        onTyped={nothing}
        onAsk={nothing}
        onMenu={nothing}
        onWatch={nothing}
        onMute={nothing}
      >
        {null}
      </ListHeader>
    </section>
  ),
}

export const WatcherEdit: StoryObj = {
  render: () => (
    <div className="h-dvh bg-canvas">
      <WatcherDialog
        words={words}
        watcher={watchers[1]}
        demo={false}
        onClose={nothing}
        onSaved={nothing}
        onRemoved={nothing}
      />
    </div>
  ),
}

// Muting what is searched: for how long, and what would leave the lists.
export const Mute: StoryObj = {
  beforeEach: () => {
    const was = api.previewMute
    api.previewMute = () => Promise.resolve({ matches: 14, items: items.slice(0, 5) })
    return () => {
      api.previewMute = was
    }
  },
  render: () => (
    <div className="h-dvh bg-canvas">
      <MuteDialog words={words} typed="elezioni" onClose={nothing} onMuted={nothing} />
    </div>
  ),
}

// A collection shared as a feed: the switch, the address, what each article has, a new address.
const withFeed = (feed: LabelFeed | null) => () => {
  const was = api.labelFeed
  api.labelFeed = () => Promise.resolve({ feed })
  return () => {
    api.labelFeed = was
  }
}
const sharing = () => (
  <div className="h-dvh bg-canvas">
    <ShareFeed words={words} label="Per Anna" onClose={nothing} onChanged={nothing} />
  </div>
)
const address = 'https://read.example.com/feed/Wq3vZk8nT1xYb6LmRc0dHgQpE2sJfUaNoV9iKt7MBwXe'
export const ShareOff: StoryObj = { beforeEach: withFeed(null), render: sharing }
export const ShareOn: StoryObj = {
  beforeEach: withFeed({ url: address, whole: false, since: '2026-12-23T08:00:00Z' }),
  render: sharing,
}

// "Mark all read" asks first: how many, and where.
export const MarkAll: StoryObj = {
  render: () => (
    <div className="h-dvh bg-canvas">
      <MarkAllDialog words={words} title={words.everything} count={42} onYes={nothing} onClose={nothing} />
    </div>
  ),
}

// The five are done and no other article is left: it says so, with no button that would do nothing.
export const NothingLeft: StoryObj = {
  render: () => (
    <div className="bg-canvas py-1">
      <Pause words={words} rest={0} onGo={nothing} onStop={nothing} />
    </div>
  ),
}

// Who follows nothing: one address to write.
export const FirstAddress: StoryObj = {
  render: () => (
    <div className="flex min-h-dvh bg-canvas">
      <FirstSource words={words} onLook={nothing} onImport={nothing} onMail={nothing} onMenu={nothing} />
    </div>
  ),
}

// An empty list with nothing followed yet, and the keys that show beside a list once it has articles.
export const FirstLook: StoryObj = {
  render: () => (
    <div className="grid bg-canvas lg:grid-cols-2">
      <EmptyList words={words} place={{ show: 'unread' }} noSources onAdd={nothing} onImport={nothing} />
      <div className="h-80 bg-surface">
        <Keys words={words} />
      </div>
    </div>
  ),
}

const saidEpisode: Item = {
  ...article,
  title: 'Perché le città tornano a piantare alberi',
  source: 'Radio Quartiere',
  author: undefined,
  entities: [],
  labels: [],
  enclosureUrl: 'https://example.org/alberi.mp3',
  enclosureType: 'audio/mpeg',
  duration: 3250,
  position: 1880,
  transcript: true,
  page: 'said',
  content: `<p>Con Marta Ferri, che cura il verde di Bologna da vent’anni.</p><hr>
<p data-at="1862" data-clock="31:02"><strong>Luca:</strong> E quindi un albero adulto quanto raffresca, in una strada stretta?</p>
<p data-at="1870" data-clock="31:10"><strong>Marta:</strong> Dipende da che strada è. In una via con le case alte da tutte e due le parti contano di più i muri. Ma dove batte il sole dal mattino, sotto la chioma ci sono anche quattro gradi in meno.</p>
<p data-at="1891" data-clock="31:31"><strong>Luca:</strong> Quattro gradi sono la differenza tra uscire e non uscire.</p>
<p data-at="1896" data-clock="31:36"><strong>Marta:</strong> Per un anziano, sì. È per questo che oggi si parte dalle fermate dell’autobus e non dai parchi.</p>`,
}

export const Article: StoryObj = {
  render: () => (
    <article className="bg-surface">
      <ArticleView
        words={words}
        item={article}
        lang="it"
        labels={labels.map((l) => l.label)}
        ai
        summary={
          'L’Unione stringe le regole sull’intelligenza artificiale **dove un errore costa caro**.\n\n- Regole più strette per **scuole, ospedali e tribunali**.\n- Chi le usa deve dire *come* decide la macchina.\n- In vigore dal **2028**.'
        }
        similar={similar}
        onSummarise={nothing}
        onAbout={nothing}
        onOpen={nothing}
        onBack={nothing}
        onPatch={nothing}
        onLabel={nothing}
        onRemoveAILabels={nothing}
        onKeep={nothing}
        onMark={nothing}
        onMarkNote={nothing}
        onUnmark={nothing}
      />
    </article>
  ),
}

// The size and the width of the text, in the menu above an article; and the largest size, where only what is read grows.
export const TextLook: StoryObj = {
  render: () => (
    <div className="w-64 p-1">
      <TextLookPanel words={words} look={{ size: 'large', width: 'default' }} onChange={nothing} />
    </div>
  ),
}

export const LargestText: StoryObj = {
  ...Article,
  decorators: [
    (Story) => (
      <div style={{ '--read-scale': textScale.largest } as CSSProperties}>
        <Story />
      </div>
    ),
  ],
}

// Collections by the AI: a small spark on what it put there, a dashed outline on one it made, and one button to take
// them all off. In the list only the made one looks different; opened, it can be kept.
export const CollectedArticle: StoryObj = {
  render: () => (
    <article className="bg-surface">
      <ArticleView
        words={words}
        item={{
          ...article,
          labels: ['da rileggere', 'lavoro', 'Europa'],
          aiLabels: [{ label: 'lavoro' }, { label: 'Europa', temporary: true }],
        }}
        lang="it"
        labels={labels.map((l) => l.label)}
        ai
        similar={[]}
        onSummarise={nothing}
        onAbout={nothing}
        onOpen={nothing}
        onBack={nothing}
        onPatch={nothing}
        onLabel={nothing}
        onRemoveAILabels={nothing}
        onKeep={nothing}
        onMark={nothing}
        onMarkNote={nothing}
        onUnmark={nothing}
      />
    </article>
  ),
}

export const CollectedList: StoryObj = {
  render: () => (
    <div className="flex h-dvh bg-canvas">
      <div className="w-60 border-r border-default max-lg:hidden">
        <AppSidebar
          words={words}
          me={{ email: 'ada@example.com', name: 'Ada' }}
          version="0.4.0"
          place={{ show: 'all', label: 'Europa' }}
          sources={sources.slice(0, 2)}
          labels={[...labels, { label: 'Europa', unread: 2, temporary: true }]}
          talked={[]}
          watchers={[]}
          onPlace={nothing}
          onNewWatcher={nothing}
          onMemory={nothing}
          onStatsPage={nothing}
          onGalaxyPage={nothing}
          onSourcesPage={nothing}
          onRoutesPage={nothing}
          onSearch={nothing}
          onAdd={nothing}
          onSettings={nothing}
        />
      </div>
      <section className="w-full max-w-[400px]">
        <ListHeader
          help="deciding"
          words={words}
          title="Europa"
          count={0}
          typed=""
          canAsk
          asking={false}
          onTyped={nothing}
          onAsk={nothing}
          onMenu={nothing}
          onKeep={nothing}
        >
          {null}
        </ListHeader>
        <ul className="px-2 pb-4">
          {[items[0], items[3]].map((it, i) => (
            <ItemRow
              key={it.id}
              item={{
                ...it,
                labels: i ? ['Europa'] : ['Europa', 'lavoro'],
                aiLabels: [{ label: 'Europa', temporary: true }],
              }}
              words={words}
              lang="it"
              active={false}
              now={NOW}
              onOpen={nothing}
            />
          ))}
        </ul>
      </section>
    </div>
  ),
}

// The end of an article: its feed cut it and the rest is being read from its page; read whole; or its page is closed.
export const ArticleWhole: StoryObj = {
  render: () => (
    <article className="flex max-w-[38rem] flex-col bg-surface px-5 pb-10">
      <WholeText words={words} item={article} work="reading" onPage={nothing} />
      <WholeText words={words} item={{ ...article, page: 'read' }} onPage={nothing} onFeed={nothing} />
      <WholeText words={words} item={article} work="failed" onPage={nothing} />
      <WholeText words={words} item={article} work="no-more" onPage={nothing} />
      <WholeText words={words} item={article} onPage={nothing} />
    </article>
  ),
}

// An episode with what is said in it: its notes, then each paragraph with its time, and the one being said standing out.
export const EpisodeSaid: StoryObj = {
  render: () => (
    <PlayerContext value={still({ item: saidEpisode, state: 'playing', at: 1893, length: 3250 })}>
      <article className="bg-surface">
        <ArticleView
          words={words}
          item={saidEpisode}
          lang="it"
          labels={[]}
          ai={false}
          similar={[]}
          onSummarise={nothing}
          onAbout={nothing}
          onOpen={nothing}
          onBack={nothing}
          onPatch={nothing}
          onLabel={nothing}
          onRemoveAILabels={nothing}
          onKeep={nothing}
          onMark={nothing}
          onMarkNote={nothing}
          onUnmark={nothing}
          onPage={nothing}
          onFeed={nothing}
        />
      </article>
    </PlayerContext>
  ),
}

// Under an article: having it said by a better voice, what it takes, how far it got, and whose voice it is.
export const ArticleSpeech: StoryObj = {
  render: () => {
    const takes = { characters: 9240, seconds: 640, by: 'kokoro', voice: 'if_sara', host: 'voce.example' }
    const states: SoundWork[] = [
      { ...takes, state: 'none' },
      { ...takes, state: 'making', done: 190 },
      { ...takes, state: 'failed', done: 190, why: 'key' },
    ]
    api.speech = async (id) => states[id]
    const spoken = { by: takes.by, voice: takes.voice, seconds: 640, marks: [] }
    return (
      <article className="flex max-w-[38rem] flex-col bg-surface px-5 pb-10">
        {states.map((_, id) => (
          <MakeSpeech
            key={id}
            words={words}
            item={{ ...saidEpisode, id }}
            onListen={nothing}
            onChange={nothing}
            onRemove={nothing}
          />
        ))}
        <MakeSpeech
          words={words}
          item={{ ...saidEpisode, spoken }}
          onListen={nothing}
          onChange={nothing}
          onRemove={nothing}
        />
      </article>
    )
  },
}

// Under an episode without a transcript: writing one, what it takes, how far it got, and why it stopped.
export const EpisodeWrite: StoryObj = {
  render: () => {
    const takes = { seconds: 3250, by: 'whisper-large-v3', host: 'voce.example' }
    const states: SoundWork[] = [
      { ...takes, state: 'none' },
      { ...takes, state: 'writing', done: 720 },
      { ...takes, state: 'failed', done: 720, why: 'limit' },
    ]
    api.transcript = async (id) => states[id]
    return (
      <article className="flex max-w-[38rem] flex-col bg-surface px-5 pb-10">
        {states.map((_, id) => (
          <WriteSaid key={id} words={words} item={{ ...saidEpisode, id }} onWritten={nothing} />
        ))}
        <WholeText words={words} item={{ ...saidEpisode, transcript: false, saidBy: takes.by }} onPage={nothing} />
      </article>
    )
  },
}

// An article said by the device's voice: the player with its voices, every action, and the paragraph being said.
export const ArticleHeard: StoryObj = {
  render: () => (
    <PlayerContext
      value={still({
        item: article,
        state: 'playing',
        at: 47,
        length: 312,
        place: 1,
        voice: {
          uri: 'alice',
          all: [
            { uri: 'alice', name: 'Alice' },
            { uri: 'luca', name: 'Luca' },
          ],
        },
      })}
    >
      <article className="bg-surface">
        <ArticleView
          words={words}
          item={article}
          lang="it"
          labels={[]}
          ai
          similar={[]}
          onSummarise={nothing}
          onAbout={nothing}
          onOpen={nothing}
          onBack={nothing}
          onPatch={nothing}
          onCorrect={nothing}
          otd={{ linked: true, sent: false }}
          onLabel={nothing}
          onRemoveAILabels={nothing}
          onKeep={nothing}
          onMark={nothing}
          onMarkNote={nothing}
          onUnmark={nothing}
          onPage={nothing}
          onFeed={nothing}
        />
      </article>
    </PlayerContext>
  ),
}

// «Lo sai già»: what the person already kept close to the article, with their highlight and note.
export const ArticleKnown: StoryObj = {
  render: () => (
    <article className="bg-surface">
      <ArticleView
        words={words}
        item={article}
        lang="it"
        labels={[]}
        ai={false}
        similar={[]}
        known={[
          {
            id: 1,
            url: 'https://example.org/ai-act',
            title: 'AI Act, cosa cambia davvero per chi scrive software',
            source: 'Wired Italia',
            published: article.published,
            category: 'Europa',
            keptAt: new Date(Date.UTC(2026, 9, 3)).toISOString(),
            marks: [
              {
                id: 1,
                quote: 'Le regole più dure valgono solo dove un errore costa caro: scuole, ospedali, tribunali.',
                note: 'Il punto da ricordare quando ne parlano come di un divieto.',
                at: 0,
                createdAt: new Date(Date.UTC(2026, 9, 3)).toISOString(),
                keptId: 1,
              },
            ],
            markCount: 1,
            noteCount: 1,
          },
          {
            id: 2,
            url: 'https://example.org/ai-act-2',
            title: 'Chi controllerà l’AI Act',
            source: 'Il Post',
            published: article.published,
            category: 'Europa',
            keptAt: new Date(Date.UTC(2026, 10, 12)).toISOString(),
            marks: [],
            markCount: 0,
            noteCount: 0,
          },
        ]}
        onSummarise={nothing}
        onAbout={nothing}
        onOpen={nothing}
        onBack={nothing}
        onPatch={nothing}
        onLabel={nothing}
        onRemoveAILabels={nothing}
        onKeep={nothing}
        onMark={nothing}
        onMarkNote={nothing}
        onUnmark={nothing}
        onOpenKept={nothing}
      />
    </article>
  ),
}

// The sidebar, as OpenTodo's (Proposals/shell, A): on a computer it is always there; on a phone it is the drawer.
export const Sidebar: StoryObj = {
  render: () => (
    <div className="h-dvh w-60 border-r border-default bg-canvas">
      <AppSidebar
        words={words}
        me={{ email: 'ada@example.com', name: 'Ada' }}
        version="0.4.0"
        place={{ show: 'unread', source: sources[0].id }}
        sources={sources}
        labels={labels}
        talked={talked.slice(0, 4)}
        watchers={watchers}
        onPlace={nothing}
        onNewWatcher={nothing}
        onMemory={nothing}
        onStatsPage={nothing}
        onGalaxyPage={nothing}
        onSourcesPage={nothing}
        onRoutesPage={nothing}
        onSearch={nothing}
        onAdd={nothing}
        onSettings={nothing}
      />
    </div>
  ),
}

// The sidebar folded to icons, with the button on its edge that opens it.
export const SidebarStrip: StoryObj = {
  render: () => (
    <div className="relative h-dvh w-14 border-r border-default bg-canvas">
      <AppSidebar
        strip
        words={words}
        me={{ email: 'ada@example.com', name: 'Ada' }}
        version="0.4.0"
        place={{ show: 'unread', source: sources[0].id }}
        sources={sources}
        labels={labels}
        talked={talked.slice(0, 4)}
        watchers={watchers}
        onPlace={nothing}
        onNewWatcher={nothing}
        onMemory={nothing}
        onStatsPage={nothing}
        onGalaxyPage={nothing}
        onSourcesPage={nothing}
        onRoutesPage={nothing}
        onSearch={nothing}
        onAdd={nothing}
        onSettings={nothing}
      />
      <SidebarEdge words={words} strip onToggle={nothing} />
    </div>
  ),
}

export const Answer: StoryObj = {
  render: () => (
    <div className="max-w-[400px] py-2">
      <AnswerPanel
        words={words}
        asking={false}
        answer={{
          question: 'Cosa ha deciso l’Unione Europea sull’intelligenza artificiale?',
          text: 'Ha approvato regole più strette per i sistemi usati da scuole, ospedali e tribunali [1], in vigore dal 2028 [2].',
          sources: [
            { n: 1, id: 1, title: items[0].title, source: items[0].source, url: '' },
            { n: 2, id: 5, title: items[4].title, source: items[4].source, url: '' },
          ],
        }}
        onOpen={nothing}
        onClose={nothing}
      />
    </div>
  ),
}

export const Edition: StoryObj = {
  render: () => (
    <article className="min-h-dvh bg-surface">
      <EditionView
        words={words}
        lang="it"
        edition={edition}
        now={NOW}
        onOpen={nothing}
        onBack={nothing}
        onFinish={nothing}
      />
    </article>
  ),
}

export const EditionFinished: StoryObj = {
  render: () => (
    <article className="min-h-dvh bg-surface">
      <EditionView
        words={words}
        lang="it"
        edition={{ ...edition, stories: [], more: 0 }}
        finished
        now={NOW}
        onOpen={nothing}
        onBack={nothing}
        onFinish={nothing}
      />
    </article>
  ),
}

// A page shared to Read from the phone's share menu (Proposals/mobile, "Dal telefono").
export const Share: StoryObj = {
  render: () => (
    <ShareSheet
      words={words}
      shared={{ title: 'Come funziona il nuovo sistema elettorale, spiegato bene', url: 'https://www.ilpost.it/legge' }}
      onKept={nothing}
      onFollow={nothing}
      onKnow={nothing}
      onSearch={nothing}
      onClose={nothing}
    />
  ),
}

const deciding = (selected: boolean): Decide => ({
  selected,
  collections: labels.map((l) => l.label),
  onLater: nothing,
  onCollect: nothing,
  onSkip: nothing,
})

// The five of today with the day beside them (Proposals/five-page, C · La giornata accanto): one read, the second with
// its actions, as under the pointer or the keys; on a phone the day follows the five.
export const Five: StoryObj = {
  render: function Render() {
    const day = (after: boolean) => (
      <Day
        words={words}
        lang="it"
        today={today}
        sources={sources}
        now={NOW}
        onOpen={nothing}
        onCorrect={nothing}
        onAgain={nothing}
        onHow={nothing}
        onPlace={nothing}
        after={after}
      />
    )
    return (
      <div className="flex min-h-dvh bg-canvas">
        <main className="min-w-0 flex-1 border-default lg:max-w-[28.75rem] lg:border-r">
          <div className="max-lg:hidden">
            <ListHeader
              help="five"
              words={words}
              title={words.yourPicks(5)}
              count={0}
              typed=""
              canAsk
              asking={false}
              onTyped={nothing}
              onAsk={nothing}
              onMenu={nothing}
            >
              {null}
            </ListHeader>
          </div>
          <FivePage
            words={words}
            lang="it"
            today={today}
            items={today.picks}
            rest={25}
            now={NOW}
            decide={(it) => deciding(it.id === today.picks[1].id)}
            onOpen={nothing}
            onCorrect={nothing}
            onMore={nothing}
            onStop={nothing}
            onMenu={nothing}
          >
            <div className="mt-4 border-t border-default lg:hidden">{day(true)}</div>
          </FivePage>
        </main>
        <div className="flex-1 bg-surface max-lg:hidden">{day(true)}</div>
      </div>
    )
  },
}

// What a card has no room for, from its reason or, without a pointer, from its dots.
export const CardReasons: StoryObj = {
  render: () => (
    <CardSheet
      item={today.picks[1]}
      words={words}
      lang="it"
      reasons={reasonsOf(today.picks[1], words, 'it')}
      decide={deciding(false)}
      onCorrect={nothing}
      onClose={nothing}
    />
  ),
}

// While an article is dragged from a list, over the sidebar: what it already has is ticked.
export const Dragging: StoryObj = {
  render: () => (
    <div className="relative h-[760px] w-72 bg-canvas">
      <DropPanel
        words={words}
        lang="it"
        now={new Date(2026, 11, 22, 10)}
        item={{ ...items[0], labels: [labels[0].label], later: 'someday', kept: 1 }}
        keptIn="Tecnica/Basi di dati"
        labels={labels}
        categories={[
          { path: 'Cucina', n: 3 },
          { path: 'Tecnica', n: 5 },
          { path: 'Tecnica/Basi di dati', n: 2 },
        ]}
      />
    </div>
  ),
}
