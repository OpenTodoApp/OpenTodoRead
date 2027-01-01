import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState, type ComponentProps, type CSSProperties } from 'react'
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
import { CollectionPlaces, PagesIn } from './CollectionParts'
import { CollectMenu } from './DecideMenus'
import { CardSheet } from './CardSheet'
import { DropPanel } from './DropPanel'
import { Edits } from './Edits'
import { EditionView } from './EditionView'
import { ExplorePage } from './ExplorePage'
import { notSearched, sites } from '../discover/fixtures'
import { starters } from '../sources/fixtures'
import { FirstSource } from './FirstSource'
import { ItemRow, type Decide } from './ItemRow'
import { Piece } from './Piece'
import { Keys } from './Keys'
import { CompactRow } from './CompactRow'
import { ListHeader } from './ListHeader'
import { EmptyList, WebNote } from './ListNotes'
import { MarkAllDialog } from './MarkAllDialog'
import { Pause } from './pace'
import { reasonsOf } from './reasons'
import { Pills } from './Pills'
import { Sidebar as AppSidebar, SidebarEdge } from './Sidebar'
import { AskPassage } from '../memory/AskPassage'
import { SavePage } from './SavePage'
import { SearchField } from './SearchField'
import { SelectionBar } from './SelectionBar'
import { ShareSheet } from './ShareSheet'
import { TabBar } from './TabBar'
import { TodayPage } from './TodayPage'
import { cardsGrid } from './useLook'
import { WhyThese } from './WhyThese'
import {
  api,
  type Changes,
  type Item,
  type LabelFeed,
  type Mark,
  type Pin,
  type SoundWork,
  type Translation,
} from '../api'
import { still } from '../player/still'
import { PlayerContext } from '../player/usePlayer'
import { ShareFeed } from './ShareFeed'
import { MuteDialog } from './MuteDialog'
import { setTextLook, textScale } from './textLook'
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
        lang="it"
        onSearch={nothing}
        onMenu={nothing}
        onMarkAll={nothing}
      >
        <Pills place={{ show: 'unread' }} words={words} onPlace={nothing} />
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

// A list on one line each, to look through many, from the month chosen; the second is open beside it.
export const Compact: StoryObj = {
  render: () => (
    <section className="w-full max-w-[56rem]">
      <ListHeader
        help="deciding"
        words={words}
        title={words.everything}
        count={0}
        lang="it"
        onSearch={nothing}
        dates={{ of: { show: 'all' }, at: '2026-03', onPick: nothing }}
        onMenu={nothing}
        look={{ at: 'compact', run: nothing }}
      >
        {null}
      </ListHeader>
      <ul className="pb-4 lg:px-1">
        {items.map((it, i) => (
          <CompactRow
            key={it.id}
            item={it}
            words={words}
            lang="it"
            active={i === 1}
            now={NOW}
            onOpen={nothing}
            decide={{
              selected: false,
              collections: [],
              onLater: nothing,
              onSkip: nothing,
              onRead: nothing,
              onKeep: nothing,
              onCollect: async () => true,
            }}
          />
        ))}
      </ul>
    </section>
  ),
}

// A list as cards, with the toggle at the top of the list ; the second is open beside it.
export const Cards: StoryObj = {
  render: () => (
    <section className="w-full max-w-[56rem]">
      <ListHeader
        help="deciding"
        words={words}
        title={words.tabToday}
        count={30}
        lang="it"
        onSearch={nothing}
        onMenu={nothing}
        onMarkAll={nothing}
        look={{ at: 'cards', run: nothing }}
      >
        <Pills place={{ show: 'unread' }} words={words} onPlace={nothing} />
      </ListHeader>
      <ul className={cardsGrid}>
        {items.map((it, i) => (
          <Piece
            key={it.id}
            inList
            item={it}
            words={words}
            lang="it"
            active={i === 1}
            onOpen={nothing}
            onCorrect={nothing}
          />
        ))}
      </ul>
    </section>
  ),
}

// News that several sources carry has one row: the others open under it. The same as cards.
const carried = items.slice(0, 3).map((it, i) => ({
  ...it,
  read: false,
  covered: [2, 0, 1][i] || undefined,
  versions: i === 1 ? undefined : items.slice(4, i === 0 ? 6 : 5).map((v, j) => ({ ...v, read: j === 1 })),
}))
const opened: StoryObj['play'] = async ({ canvas, userEvent }) => {
  await userEvent.click(canvas.getByRole('button', { name: words.moreSources(2) }))
}
export const NewsOnce: StoryObj = {
  render: () => (
    <ul className="w-full max-w-[400px] px-2 py-4 max-lg:bg-surface">
      {carried.map((it) => (
        <ItemRow
          key={it.id}
          item={it}
          words={words}
          lang="it"
          now={NOW}
          onOpen={nothing}
          onVersion={nothing}
          onCorrect={nothing}
        />
      ))}
    </ul>
  ),
  play: opened,
}
export const NewsOnceCards: StoryObj = {
  render: () => (
    <ul className={`${cardsGrid} max-w-[56rem] py-4`}>
      {carried.map((it) => (
        <Piece key={it.id} inList item={it} words={words} lang="it" onOpen={nothing} onVersion={nothing} />
      ))}
    </ul>
  ),
  play: opened,
}

// The filters of a search: pressing one writes it in the field. A search of filters alone is a view to keep.
export const Filters: StoryObj = {
  render: function Filters() {
    const [typed, setTyped] = useState(`${words.filterGroups[0].options[1][0]} ${words.filterGroups[1].options[1][0]}`)
    return (
      <section className="w-full max-w-[640px] max-lg:bg-canvas">
        <div className="flex flex-col gap-3 p-4">
          <SearchField
            words={words}
            typed={typed}
            canAsk
            asking={false}
            onTyped={setTyped}
            onAsk={nothing}
            onWatch={nothing}
            onMute={nothing}
            filtersOpen
          />
        </div>
      </section>
    )
  },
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
          lang="it"
          onSearch={nothing}
          onMenu={nothing}
          order={{ oldest: true, onTurn: nothing }}
        >
          <Pills place={{ show: 'all' }} words={words} onPlace={nothing} />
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
      <TabBar words={words} current="explore" onTab={nothing} onAsk={nothing} />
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
        lang="it"
        onSearch={nothing}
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

// A watcher that looks on the web too, where the search engine said no last time.
export const WatcherOfTheWeb: StoryObj = {
  render: () => (
    <div className="h-dvh bg-canvas">
      <WatcherDialog
        words={words}
        watcher={{ ...watchers[1], web: true, webProblem: 'engine_limit' }}
        demo={false}
        onClose={nothing}
        onSaved={nothing}
        onRemoved={nothing}
      />
    </div>
  ),
}

// What a list says of its watcher on the web: looking, and why it could not; and an empty one that could look there.
export const WatcherOnTheWeb: StoryObj = {
  render: () => (
    <div className="flex min-h-dvh flex-col gap-4 bg-surface py-4">
      <WebNote words={words} watcher={{ ...watchers[0], web: true, webNow: true }} onEngine={nothing} />
      <WebNote words={words} watcher={{ ...watchers[0], web: true, webProblem: 'engine_key' }} onEngine={nothing} />
      <EmptyList
        words={words}
        place={{ show: 'all', watcher: watchers[0] }}
        noSources={false}
        onAdd={nothing}
        onImport={nothing}
        onWeb={nothing}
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
  // The preview is asked a moment after the words: a slow machine drew the picture before it.
  play: async ({ canvas }) => {
    await canvas.findByText(words.mutePreview(14))
  },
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
      <MarkAllDialog words={words} of={[{ title: words.everything, count: 42 }]} onYes={nothing} onClose={nothing} />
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
      <FirstSource
        words={words}
        onLook={nothing}
        onSubject={nothing}
        onStart={nothing}
        subjects={starters}
        onMail={nothing}
        onMenu={nothing}
      />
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

// A source with nothing unread: its pills, on a computer too, and the way to what was read.
export const SourceAllRead: StoryObj = {
  render: () => (
    <div className="mx-auto max-w-xl bg-canvas">
      <ListHeader help="deciding" words={words} title="Quanta" count={0} lang="it" onSearch={nothing} onMenu={nothing}>
        <Pills place={{ show: 'unread', source: 's1' }} words={words} onPlace={nothing} />
      </ListHeader>
      <EmptyList
        words={words}
        place={{ show: 'unread', source: 's1' }}
        noSources={false}
        onAdd={nothing}
        onImport={nothing}
        onAll={nothing}
      />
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
        decide={() => deciding(false)}
        words={words}
        item={article}
        lang="it"
        labels={labels.map((l) => l.label)}
        ai
        summaryWriting={{ language: 'interface', busy: false, onLanguage: nothing, onRegenerate: nothing }}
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

/** A PDF of drawn pages: without letters, so that it looks the same whatever fonts a computer has. */
function drawnPDF(pages: number): string {
  const lines = (from: number, n: number) =>
    Array.from(
      { length: n },
      (_, i) => `72 ${from - i * 18} m ${i % 5 === 4 ? 330 : 523 - ((i * 37) % 23)} ${from - i * 18} l S`,
    )
  const curve = Array.from({ length: 90 }, (_, i) => `${72 + i * 5} ${Math.round(400 + 60 * Math.sin(i / 9))} l`)
  const page = [
    '0.15 G 14 w 72 740 m 330 740 l S 0.45 G 5 w',
    ...lines(690, 11),
    '0.1 0.5 0.4 RG 2 w 72 400 m',
    ...curve,
    'S 0.45 G 5 w',
    ...lines(290, 12),
  ].join('\n')
  const kids = Array.from({ length: pages }, (_, i) => i + 4)
  const objects = [
    '<</Type/Catalog/Pages 2 0 R>>',
    `<</Type/Pages/Count ${pages}/MediaBox[0 0 595 842]/Kids[${kids.map((n) => `${n} 0 R`).join(' ')}]>>`,
    `<</Length ${page.length}>>stream\n${page}\nendstream`,
    ...kids.map(() => '<</Type/Page/Parent 2 0 R/Resources<<>>/Contents 3 0 R>>'),
  ]
  let file = '%PDF-1.7\n'
  const at = objects.map((o, i) => {
    const from = file.length
    file += `${i + 1} 0 obj\n${o}\nendobj\n`
    return from
  })
  const table = at.map((n) => `${String(n).padStart(10, '0')} 00000 n \n`).join('')
  return `${file}xref\n0 ${at.length + 1}\n0000000000 65535 f \n${table}trailer<</Size ${at.length + 1}/Root 1 0 R>>\nstartxref\n${file.length}\n%%EOF`
}

/** The server gives the file of any article. */
const withFile = () => {
  const real = window.fetch
  window.fetch = (input, init) =>
    /\/api\/v1\/items\/\d+\/file$/.test(input instanceof Request ? input.url : String(input))
      ? Promise.resolve(new Response(drawnPDF(2), { headers: { 'Content-Type': 'application/pdf' } }))
      : real(input, init)
  return () => {
    window.fetch = real
  }
}

const reading = (item: Item, more?: Partial<ComponentProps<typeof ArticleView>>) => (
  <article className="bg-surface">
    <ArticleView
      decide={() => deciding(false)}
      words={words}
      item={item}
      lang="it"
      labels={[]}
      similar={[]}
      ai={false}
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
      {...more}
    />
  </article>
)

const paper: Item = {
  ...article,
  id: 78,
  title: 'How tides work',
  author: 'Ada Sample',
  source: 'Saved',
  url: '',
  file: 'application/pdf',
  content:
    '<p>Twice a day the water climbs the shore and twice a day it leaves, pulled by the moon and, with less than half the strength, by the sun.</p><p>Figure 1. The height of the water over two weeks, in metres.</p>',
}

/** Stands for an article's own picture. */
const picture = (from: string, to: string) =>
  `data:image/svg+xml,${encodeURIComponent(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 300"><defs><linearGradient id="g" x2="0" y2="1"><stop stop-color="${from}"/><stop offset="1" stop-color="${to}"/></linearGradient></defs><rect width="400" height="300" fill="url(#g)"/><circle cx="290" cy="105" r="46" fill="white" opacity=".55"/></svg>`)}`

const hard: Item = {
  ...article,
  id: 79,
  title: 'Quanto pesa un passo',
  author: 'Ada Sample',
  content:
    '<p>Ogni passo \\(x_t\\) lascia un’impronta, e la media<sup><a href="#in-1">1</a></sup> di tutte è quella che conta, come dice <a href="https://example.com/passi">chi le misura</a>:</p>' +
    '<p>$$\\bar{x} = \\frac{1}{n}\\sum_{t=1}^{n} x_t \\qquad \\sigma = \\sqrt{\\frac{1}{n}\\sum_{t=1}^{n}(x_t-\\bar{x})^2}$$</p>' +
    '<h2>In poche righe</h2><pre data-language="python"># La media dei passi\ndef media(passi):\n    return sum(passi) / max(1, len(passi))  # mai zero</pre>' +
    '<blockquote><p>Chi cammina piano misura meglio.</p></blockquote>' +
    '<table><thead><tr><th>Terreno</th><th>Passo medio</th><th>Scarto</th><th>Misure</th></tr></thead><tbody><tr><td>Sabbia asciutta</td><td>61 cm</td><td>9 cm</td><td>1204</td></tr><tr><td>Lungofiume</td><td>74 cm</td><td>4 cm</td><td>880</td></tr></tbody></table>' +
    '<ol><li id="in-1">La media aritmetica. Quella dei passi lunghi è un’altra cosa.</li></ol>',
}

// Formulas, a note opened where its number is, code, a table.
export const HardText: StoryObj = {
  render: () => reading(hard),
  play: async ({ canvasElement }) => {
    for (let i = 0; i < 100 && !canvasElement.querySelector('math[data-drawn]'); i++)
      await new Promise((done) => setTimeout(done, 50))
    canvasElement.querySelector<HTMLElement>('.article sup a')?.click()
  },
}

const views: Item = {
  ...article,
  id: 81,
  title: 'Sei mattine sul fiume',
  author: 'Ada Sample',
  content:
    `<p>Una fotografia ogni giorno, dallo stesso ponte.</p><figure><img src="${picture('sandybrown', 'steelblue')}" alt="Il fiume all’alba" width="400" height="300"><figcaption>La prima, alle sei e un quarto.</figcaption></figure><p>Le altre, in ordine.</p><div data-gallery="">` +
    [
      ['plum', 'midnightblue', 'Nebbia'],
      ['gold', 'seagreen', 'Secca'],
      ['lightblue', 'slategray', 'Pioggia'],
      ['coral', 'indigo', 'Vento'],
      ['khaki', 'teal', 'Sereno'],
    ]
      .map(([a, b, c]) => `<figure><img src="${picture(a, b)}" alt="${c}"><figcaption>${c}</figcaption></figure>`)
      .join('') +
    '</div>',
}

export const Gallery: StoryObj = { render: () => reading(views) }

// A picture looked at alone, in the middle of the others.
export const PictureAlone: StoryObj = {
  render: () => reading(views),
  play: async ({ canvasElement }) => {
    const img = canvasElement.querySelector<HTMLImageElement>('[data-gallery] img')
    await img?.decode()
    img?.click()
  },
}

export const RightToLeft: StoryObj = {
  render: () =>
    reading({
      ...article,
      id: 80,
      title: 'القهوة في الصباح',
      author: 'Ada Sample',
      content:
        '<p>القهوة مشروب يُحضّر من بذور البن المحمصة، ويُشرب في الصباح في مدن كثيرة حول العالم.</p><blockquote><p>الصباح يبدأ بفنجان صغير.</p></blockquote><ul><li>ماء ساخن</li><li>بن مطحون</li></ul><pre data-language="sh">brew install coffee</pre>',
    }),
}

// A PDF is read as text; the switch above it shows its pages as they are.
export const Document: StoryObj = { beforeEach: withFile, render: () => reading(paper) }

const videoArticle: Item = {
  ...saidEpisode,
  id: 77,
  title: 'Perché le città tornano a piantare alberi',
  source: 'Quartiere Aperto',
  enclosureUrl: undefined,
  enclosureType: undefined,
  duration: undefined,
  position: undefined,
  transcript: undefined,
  minutes: 12,
  picture: picture('seagreen', 'darkslategray'),
  video: 'https://www.youtube-nocookie.com/embed/abcdefghijk',
}

// The page of a video: its still picture, YouTube's player only once pressed, and what is said, whose times play it.
export const VideoArticle: StoryObj = {
  render: () => (
    <article className="bg-surface">
      <ArticleView
        decide={() => deciding(false)}
        words={words}
        item={videoArticle}
        lang="it"
        labels={[]}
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
        onPage={nothing}
        onFeed={nothing}
      />
    </article>
  ),
}

// The size and the width of the text, in the menu above an article; and the largest size, where only what is read grows.
export const TextLook: StoryObj = {
  render: () => (
    <div className="w-64 p-1">
      <TextLookPanel
        words={words}
        look={{ size: 'large', width: 'default', spacing: 'default', face: 'default', flow: 'pages', names: true }}
        pages
        onChange={nothing}
      />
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
        decide={() => deciding(false)}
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
          place={{ show: 'all', label: 'Europa' }}
          home="explore"
          pins={pins}
          sources={sources.slice(0, 2)}
          watchers={watchers}
          onArrange={() => {}}
          onPlace={nothing}
          onHome={nothing}
          onTime={nothing}
          onSearch={nothing}
          onAdd={{ follow: nothing, save: nothing }}
          onSettings={nothing}
        />
      </div>
      <section className="w-full max-w-[400px]">
        <ListHeader
          help="deciding"
          words={words}
          title="Europa"
          count={0}
          lang="it"
          onSearch={nothing}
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
          decide={() => deciding(false)}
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
          decide={() => deciding(false)}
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

// What the person already kept close to the article, with their highlight and note.
export const ArticleKnown: StoryObj = {
  render: () => (
    <article className="bg-surface">
      <ArticleView
        decide={() => deciding(false)}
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
            collections: ['Europa'],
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
            collections: ['Europa'],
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

// Edited twice after it came out: the line under its facts is open on what changed.
const edits: Changes = {
  versions: [
    { id: 1, since: article.published, until: new Date(NOW - 5 * 3_600_000).toISOString() },
    { id: 2, since: new Date(NOW - 5 * 3_600_000).toISOString(), until: new Date(NOW - 2 * 3_600_000).toISOString() },
  ],
  from: 1,
  title: [
    { text: 'L’Unione stringe le regole sull’intelligenza artificiale' },
    { text: ' dal 2027', change: 'removed' },
    { text: ' dal 2028', change: 'added' },
  ],
  paragraphs: [
    {
      same: 1,
      parts: [
        { text: 'Le nuove regole valgono per scuole, ospedali e ' },
        { text: 'uffici', change: 'removed' },
        { text: 'tribunali', change: 'added' },
        { text: ', dove un errore costa caro a chi lo subisce.' },
      ],
    },
    { parts: [{ text: 'Il voto finale è atteso entro l’estate.', change: 'removed' }] },
    {
      same: 3,
      parts: [{ text: 'Una prima versione di questo articolo indicava un’altra data.', change: 'added' }],
    },
  ],
}

export const ArticleEdited: StoryObj = {
  beforeEach: () => {
    const was = api.changes
    api.changes = async () => edits
    return () => {
      api.changes = was
    }
  },
  play: async ({ canvasElement }) => {
    canvasElement.querySelector<HTMLElement>('details summary')?.click()
    await new Promise((done) => setTimeout(done, 50))
  },
  render: () => (
    <article className="bg-surface px-5 pb-8">
      <div className="mx-auto max-w-[38rem]">
        <Edits
          words={words}
          item={{ ...article, edited: new Date(NOW - 2 * 3_600_000).toISOString() }}
          lang="it"
          now={NOW}
        />
      </div>
    </article>
  ),
}

const pins: Pin[] = [
  { kind: 'watcher', ref: 'w1', name: 'SQLite' },
  { kind: 'source', ref: sources[0].id, name: sources[0].name },
  { kind: 'folder', ref: 'Scienza', name: 'Scienza' },
  { kind: 'label', ref: 'Europa', name: 'Europa' },
]

// The sidebar, as OpenTodo's (Proposals/shell, A): on a computer it is always there; on a phone it is the drawer.
export const Sidebar: StoryObj = {
  render: () => (
    <div className="h-dvh w-60 bg-sidebar">
      <AppSidebar
        words={words}
        me={{ email: 'ada@example.com', name: 'Ada' }}
        place={{ show: 'unread', source: sources[0].id }}
        home="explore"
        pins={pins}
        apps={[
          { app: 'opentodo', url: 'https://todo.example.com' },
          { app: 'family', url: 'https://home.example.com' },
        ]}
        sources={sources}
        watchers={watchers}
        onArrange={() => {}}
        onPlace={nothing}
        onHome={nothing}
        onTime={nothing}
        onSearch={nothing}
        onAdd={{ follow: nothing, save: nothing }}
        onSettings={nothing}
      />
    </div>
  ),
}

// The same with the folders and the unread counts, for who turned them on (change sidebar-folders).
export const SidebarWithFolders: StoryObj = {
  render: () => (
    <div className="h-dvh w-60 bg-sidebar">
      <AppSidebar
        words={words}
        me={{ email: 'ada@example.com', name: 'Ada' }}
        place={{ show: 'unread', source: sources[0].id }}
        home="explore"
        pins={pins.slice(0, 1)}
        sources={sources}
        watchers={watchers}
        folders
        onArrange={() => {}}
        onPlace={nothing}
        onHome={nothing}
        onTime={nothing}
        onSearch={nothing}
        onAdd={{ follow: nothing, save: nothing }}
        onSettings={nothing}
      />
    </div>
  ),
}

const explorePage = (explore: ComponentProps<typeof ExplorePage>['explore'], found = notSearched) => (
  // A search is held as the app holds it: on a computer the page scrolls in its own frame, never the window.
  <div className={found.about ? 'flex min-h-dvh bg-surface lg:h-dvh lg:min-h-0' : 'min-h-dvh bg-surface'}>
    <ExplorePage
      explore={explore}
      found={found}
      onLook={nothing}
      onFollowSubject={nothing}
      words={words}
      lang="it"
      talked={explore?.shelves.length ? talked.slice(0, 5) : []}
      labels={explore?.shelves.length ? labels : []}
      watchers={watchers}
      broken
      decide={() => deciding(false)}
      onOpen={nothing}
      onListen={() => undefined}
      onName={nothing}
      onAtlas={nothing}
      onPlace={nothing}
      onSources={nothing}
      onStats={nothing}
      onCollections={nothing}
      onNewWatcher={nothing}
      onMenu={() => {}}
    />
  </div>
)

// Everything beyond the five, to look around in: nothing is counted (Proposals/calm, A).
export const Explore: StoryObj = {
  render: () =>
    explorePage({
      unusual: { ...items[4], picture: picture('burlywood', 'sienna') },
      shelves: [
        { folder: 'Notizie', items: items.slice(0, 2) },
        { folder: 'Scienza', items: [{ ...items[2], picture: picture('lightsteelblue', 'steelblue') }, items[3]] },
        { folder: '', items: [items[5]] },
      ],
    }),
}

// Nothing unread: the ways in stay.
export const ExploreSeen: StoryObj = { render: () => explorePage({ shelves: [] }) }

// As many sites as a search can find: more than a window holds.
export const ExploreFound: StoryObj = {
  render: () =>
    explorePage(null, {
      ...notSearched,
      about: 'fisica',
      sites: [0, 1, 2].flatMap((n) => sites.map((site) => ({ site: { ...site, url: `${site.url}?${n}` } }))),
    }),
}

// The sidebar folded to icons, with the button on its edge that opens it.
export const SidebarStrip: StoryObj = {
  render: () => (
    <div className="relative h-dvh w-14 bg-sidebar">
      <AppSidebar
        strip
        words={words}
        me={{ email: 'ada@example.com', name: 'Ada' }}
        place={{ show: 'unread', source: sources[0].id }}
        home="explore"
        pins={pins}
        apps={[
          { app: 'opentodo', url: 'https://todo.example.com' },
          { app: 'family', url: 'https://home.example.com' },
        ]}
        sources={sources}
        watchers={watchers}
        onArrange={() => {}}
        onPlace={nothing}
        onHome={nothing}
        onTime={nothing}
        onSearch={nothing}
        onAdd={{ follow: nothing, save: nothing }}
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
      onSaved={nothing}
      onKept={nothing}
      onFollow={nothing}
      onKnow={nothing}
      onSearch={nothing}
      onClose={nothing}
    />
  ),
}

/** The article in the person's language, half way: what is not translated yet is as it was. */
export const Translated: StoryObj = {
  render: () => (
    <Brought
      content={article.content}
      translation={{ title: article.title, content: article.content!, translated: 6, total: 10, by: 'claude-opus-5-5' }}
    />
  ),
}

/** What the AI can be asked of the words selected. */
export const AskWords: StoryObj = {
  render: () => (
    <div className="m-6 w-[18rem] rounded-control border border-default bg-surface p-1 shadow-2">
      <AskPassage
        words={words}
        quote="una verifica umana"
        onAsk={() => Promise.resolve('')}
        onKeep={nothing}
        onClose={nothing}
      />
    </div>
  ),
}

/** A chapter of a book brought as a file: no page, no source worth naming, and the file one press away. */
export const Book: StoryObj = {
  render: () => <Brought content={article.content} />,
}

// The contents of a book, with a part and its chapters; the one being read is marked.
const lines = (n: number) => `<p>${'Twice a day the water climbs the shore, and twice a day it leaves. '.repeat(n)}</p>`
const book: Item = {
  ...paper,
  id: 79,
  title: 'The lighthouse keeper',
  file: 'application/epub+zip',
  minutes: 212,
  content:
    `<h2>Preface</h2>${lines(4)}<h2>Part one: The rock</h2><h3>1. A boat before dawn</h3>${lines(14)}` +
    `<h3>2. The hundred and forty steps</h3>${lines(20)}<h3>3. What the keeper wrote down every evening, and why nobody read it</h3>${lines(12)}` +
    `<h2>Part two: The storm</h2><h3>4. Three days of fog</h3>${lines(18)}<h3>5. The lamp goes out</h3>${lines(16)}<h2>Notes</h2>${lines(6)}`,
}
export const Contents: StoryObj = {
  render: () => <PlayerContext value={still(null)}>{reading(book)}</PlayerContext>,
  play: async ({ canvasElement }) => {
    const drawn = () => new Promise((done) => setTimeout(done, 100))
    await document.fonts.ready
    // In the second chapter; the tools are back after a little way up.
    canvasElement.querySelectorAll('.article h3')[1].scrollIntoView()
    window.scrollBy(0, 200)
    await drawn()
    window.scrollBy(0, -80)
    await drawn()
    canvasElement.querySelector<HTMLElement>(`[aria-label="${words.contents}"]`)!.click()
  },
}

/** Alone in a wide window the contents are in the margin; the keys are on a paragraph. On a phone, its end with the next. */
export const Beside: StoryObj = {
  render: () => <PlayerContext value={still(null)}>{reading(book, { whole: true, next: paper })}</PlayerContext>,
  play: async ({ canvasElement }) => {
    const drawn = () => new Promise((done) => setTimeout(done, 200))
    await document.fonts.ready
    await drawn()
    if (innerWidth < 1024) return window.scrollTo(0, document.documentElement.scrollHeight)
    canvasElement.querySelectorAll('.article h3')[1].scrollIntoView()
    await drawn()
    for (const key of ['.', '.']) window.dispatchEvent(new KeyboardEvent('keydown', { key }))
    await drawn()
  },
}

/** A long text in pages, as in a book: two side by side on a computer. The second screen, after a turn. */
export const InPages: StoryObj = {
  beforeEach: () => {
    setTextLook({ flow: 'pages' })
    return () => setTextLook({ flow: 'scroll' })
  },
  render: () => (
    <div className="lg:h-dvh lg:*:h-full">
      <PlayerContext value={still(null)}>{reading(book)}</PlayerContext>
    </div>
  ),
  play: async ({ canvasElement }) => {
    await document.fonts.ready
    const pages = canvasElement.querySelector('[data-pages]')!
    pages.scrollTo({ left: pages.clientWidth, behavior: 'instant' })
    await new Promise((done) => setTimeout(done, 300))
  },
}

/** A PDF made of pictures of its pages: there is only the file, which opens on them. */
export const PicturesOfPages: StoryObj = {
  beforeEach: withFile,
  render: () => <Brought content="" />,
}

function Brought({ content, translation }: { content?: string; translation?: Translation }) {
  return (
    <article className="bg-surface">
      <ArticleView
        decide={() => deciding(false)}
        words={words}
        item={{
          ...article,
          url: '',
          title: 'Alice nel paese delle meraviglie',
          author: 'Lewis Carroll',
          source: 'Salvati',
          file: content ? 'application/epub+zip' : 'application/pdf',
          content,
          summary: '',
          labels: [],
        }}
        lang="it"
        translation={translation}
        onTranslate={nothing}
        onInto={nothing}
        labels={[]}
        ai={false}
        similar={[]}
        onSummarise={nothing}
        onAbout={nothing}
        onOpen={nothing}
        onBack={nothing}
        onPatch={nothing}
        onLabel={nothing}
        onMark={nothing}
        onMarkNote={nothing}
        onUnmark={nothing}
        onRemoveAILabels={nothing}
        onKeep={nothing}
      />
    </article>
  )
}

/** A page from anywhere, by its address, put in Later. */
export const SaveAPage: StoryObj = {
  render: () => <SavePage words={words} onSaved={nothing} onClose={nothing} />,
}

function deciding(selected: boolean): Decide {
  return {
    selected,
    collections: labels.map((l) => l.label),
    onLater: nothing,
    onCollect: async () => true,
    onSkip: nothing,
    onRead: nothing,
    onKeep: nothing,
  }
}

/** The person is choosing: the first and the third are ticked. */
const choosing = (i: number): Decide => ({ ...deciding(i === 1), picked: i % 2 === 0, onPick: nothing })
const selection = (
  <SelectionBar
    words={words}
    lang="it"
    ids={new Set(items.filter((_, i) => i % 2 === 0).map((i) => i.id))}
    items={items}
    collections={labels.map((l) => l.label)}
    sources={items.slice(0, 1).map((i) => ({ id: i.sourceId, name: i.source }))}
    onAll={nothing}
    onDo={async () => true}
    onDone={nothing}
  />
)

// Deciding on many at once: the rows, then the cards.
export const Choosing: StoryObj = {
  render: () => (
    <section className="max-w-[46rem] max-lg:pb-40">
      <ul className="row-list px-2">
        {items.slice(0, 4).map((it, i) => (
          <ItemRow key={it.id} item={it} words={words} lang="it" now={NOW} onOpen={nothing} decide={choosing(i)} />
        ))}
      </ul>
      <ul className={cardsGrid}>
        {items.slice(0, 2).map((it, i) => (
          <Piece key={it.id} inList item={it} words={words} lang="it" onOpen={nothing} decide={choosing(i)} />
        ))}
      </ul>
      {selection}
    </section>
  ),
}
export const ChoosingAll: StoryObj = {
  render: () => <section className="grid min-h-dvh max-w-[46rem] content-end">{selection}</section>,
  play: async ({ canvas, userEvent }) => {
    // The menu opens beside its button, which moves when the bar's own typeface arrives.
    await document.fonts.ready
    await userEvent.click(canvas.getByRole('button', { name: words.many.all }))
  },
}

const marks: Mark[] = [
  {
    id: 1,
    quote: 'Sono una lettera alla persona che lo aprirà fra dieci anni, che di solito sei tu.',
    at: 0,
    note: 'Vale anche per i commenti nel codice.',
    createdAt: '2026-03-14T10:00:00Z',
    keptId: 4,
    title: 'Elogio delle note a margine',
  },
  { id: 2, quote: 'Un ripristino è la prova.', at: 0, createdAt: '2026-08-02T10:00:00Z', keptId: 5, title: 'Le copie' },
]

const todayPage = (picks: Item[], more: boolean, waiting: Item[] = [], away?: number) => (
  <main className="min-h-dvh bg-surface">
    <TodayPage
      words={words}
      lang="it"
      me={{ email: 'ada@example.com', name: 'Ada' }}
      now={NOW}
      picks={picks}
      waiting={waiting}
      halfway={picks.some((p) => !p.read) ? { ...items[1], title: 'Le case in cui siamo cresciuti' } : undefined}
      more={more}
      away={away}
      onSkipRest={away ? nothing : undefined}
      decide={(it) => deciding(it.id === picks[2]?.id && !it.read)}
      onOpen={nothing}
      onListen={() => nothing}
      onCorrect={nothing}
      onResume={nothing}
      onLetGo={nothing}
      onMore={nothing}
      onExplore={nothing}
      onWhy={nothing}
      onAdd={nothing}
      onMenu={nothing}
    />
  </main>
)

// Today as a page that begins and ends (Proposals/calm, A · La soglia): one article large, the keys on another, one read.
export const Today: StoryObj = {
  render: () =>
    todayPage(
      today.picks.map((p, i) => ({
        ...p,
        read: i === 1,
        picture: [picture('burlywood', 'sienna'), undefined, picture('lightsteelblue', 'steelblue')][i],
      })),
      true,
    ),
}

// Without a picture an article has only its words.
export const TodayWords: StoryObj = { render: () => todayPage(today.picks.slice(0, 3), true) }

// A day that brought one article goes on with what waits under To read.
export const TodayThin: StoryObj = {
  render: () =>
    todayPage([{ ...today.picks[0], read: false }], false, [
      { ...items[2], id: 801 },
      { ...items[3], id: 802 },
    ]),
}

// Back after nine days: five from all of them, and the rest can be skipped at the end.
export const TodayBack: StoryObj = {
  render: () =>
    todayPage(
      today.picks.map((p) => ({ ...p, read: false })),
      true,
      [],
      9,
    ),
}

// All read, and nothing else to read: the page ends all the same.
export const TodayOver: StoryObj = {
  render: () =>
    todayPage(
      today.picks.map((p) => ({ ...p, read: true })),
      false,
    ),
}

// Why these, for who asks: each with its reason, and from how many.
export const WhyTheseFive: StoryObj = {
  render: () => (
    <WhyThese
      words={words}
      lang="it"
      today={today}
      onOpen={nothing}
      onAgain={nothing}
      onHow={nothing}
      onClose={nothing}
    />
  ),
}

// Reading with nothing around: the note beside its words, or under them on a phone; at the end one article more.
export const ArticleNoted: StoryObj = {
  render: () => (
    <article className="h-dvh overflow-y-auto bg-surface">
      <ArticleView
        decide={() => deciding(false)}
        words={words}
        item={{
          ...article,
          kept: 4,
          content:
            '<p>I corvi di un incrocio lasciano cadere le noci quando è rosso, e le raccolgono al rosso dopo. Quest’autunno una classe di dodicenni si è seduta lì con i quaderni, e ha contato.</p><p>In nove giorni l’hanno visto 214 volte. Hanno visto anche che i giovani guardano i vecchi per settimane, prima di provare.</p><p>La maestra dice che il difficile non è stato contare.</p>',
        }}
        lang="it"
        labels={[]}
        ai
        whole
        next={today.picks[2]}
        marks={[
          { ...marks[0], quote: 'i giovani guardano i vecchi per settimane', note: 'Come noi con il pane.' },
          { ...marks[1], quote: 'prima di provare', note: 'Farlo vedere ad Anna.' },
        ]}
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

// The collections of an article, in the sheet or under the bar of its card.
export const Collections: StoryObj = {
  render: () => (
    <div className="w-72 rounded-card bg-pop p-1">
      <CollectMenu
        words={words}
        collections={[...labels.map((l) => l.label), 'Tecnica', 'Tecnica/Basi di dati']}
        chosen={[labels[0].label, 'Tecnica/Basi di dati']}
        onChoose={async () => true}
        onClose={nothing}
      />
    </div>
  ),
}

// A collection inside another, with collections in it, and first what is no article of a source.
export const InsideACollection: StoryObj = {
  name: 'Una raccolta dentro un’altra',
  render: () => (
    <div className="page flex min-h-dvh flex-col gap-3 bg-canvas pt-6">
      <h1 className="page-title">Tecnica › Basi di dati</h1>
      <CollectionPlaces
        words={words}
        collections={['Tecnica', 'Tecnica/Basi di dati', 'Tecnica/Basi di dati/Grafi', 'Tecnica/Basi di dati/SQLite']}
        at="Tecnica/Basi di dati"
        onCollection={nothing}
      />
      <ul className="row-list">
        <PagesIn
          words={words}
          lang="it"
          collection="Tecnica/Basi di dati"
          pages={[
            {
              id: 1,
              url: '',
              title: 'Designing Data-Intensive Applications',
              source: 'Kindle',
              category: 'Tecnica/Basi di dati',
              collections: ['Tecnica/Basi di dati'],
              keptAt: '2026-11-02T10:00:00Z',
              marks: [],
              markCount: 0,
              noteCount: 0,
            },
            {
              id: 2,
              url: 'https://sqlite.org/whentouse.html',
              title: 'Appropriate Uses For SQLite',
              source: 'sqlite.org',
              category: 'Tecnica/Basi di dati/SQLite',
              collections: ['Tecnica/Basi di dati/SQLite'],
              keptAt: '2026-10-12T10:00:00Z',
              marks: [],
              markCount: 0,
              noteCount: 0,
            },
          ]}
          onOpen={nothing}
          onChanged={nothing}
        />
      </ul>
    </div>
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
        item={{ ...items[0], labels: [labels[0].label, 'Tecnica/Basi di dati'], later: 'someday', kept: 1 }}
        labels={[...labels, { label: 'Tecnica', unread: 0 }, { label: 'Tecnica/Basi di dati', unread: 0 }]}
      />
    </div>
  ),
}
