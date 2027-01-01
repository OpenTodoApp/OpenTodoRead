import { heard } from './offline/reach'
import type { Hue } from './ui'
import type { ThemeDocument } from './theme/kit/theme-kit.js'
import type { Words } from './i18n/words'
import { translateInto } from './reader/languages'

/** The server's API, as the app uses it. Every call is same-origin; the cookie signs in. */

/** The covers Read draws for a person, beside their initials (ui/Face.tsx). */
export type Cover = 'sun' | 'arches' | 'tiles' | 'peaks' | 'moon'
export type Drawn = { kind: 'initials' | Cover; hue: Hue }
/** How a person is drawn; their photo's version changes with it. */
export type FaceOf = Drawn | { kind: 'photo'; version: string }
export type Person = { email: string; name: string; face?: FaceOf; demo?: boolean; sso?: SSO }
/** The owner's OpenID Connect provider: whether they connected it, and as whom. */
export type SSO = { name: string; only: boolean; connected: boolean; as?: string }
export type Status = {
  version: string
  demo: boolean
  setup: boolean
  me?: Person
  ai?: boolean
  sso?: Pick<SSO, 'name' | 'only'>
}
/** How the app looks: a theme for each side, `builtin:<id>` or `user:<id>`. */
export type Mode = 'system' | 'light' | 'dark'
export type Side = 'light' | 'dark'
export type Theme = { id: string; name: string; author: string; kind: Side; theme?: ThemeDocument }
/** What can be changed of the appearance; what is left out stays. */
export type AppearanceChange = Partial<
  Pick<
    Appearance,
    | 'mode'
    | 'accent'
    | 'sidebarFolders'
    | 'fiveAtATime'
    | 'suggestions'
    | 'readAtEnd'
    | 'fiveFirst'
    | 'newsOnce'
    | 'welcomeBack'
    | 'advance'
    | 'readOnNext'
    | 'keys'
    | Side
  >
>
export type Appearance = {
  mode: Mode
  light: string
  dark: string
  accent: string
  sidebarFolders?: boolean
  /** On until the person says otherwise; one kept on the device before they existed has neither. */
  fiveAtATime?: boolean
  suggestions?: boolean
  /** An article is read once its end is reached. */
  readAtEnd?: boolean
  /** The app opens on the five of today; else on every unread article, by date. */
  fiveFirst?: boolean
  /** Several articles on the same news are one row; else each has its own. */
  newsOnce?: boolean
  /** After days away, the five are chosen from all of them. */
  welcomeBack?: boolean
  /** Read, Later and Skip in an article open the next one; else they go back to the list. */
  advance?: boolean
  /** Going to the next article marks the one that was open read. Off at first. */
  readOnNext?: boolean
  /** The keyboard shortcuts the person changed (keys/shortcuts.ts). */
  keys?: Record<string, string[]>
  themes: Theme[]
}
export type Source = {
  id: string
  url: string
  name: string
  title: string
  siteUrl: string
  folder: string
  unread: number
  /** How many of the unread are episodes: they are in no list of articles, but in the podcasts' own place. */
  episodes?: number
  /** It is a podcast, with its cover and what it says of itself. */
  podcast?: boolean
  picture?: string
  about?: string
  lastFetch?: string
  nextFetch?: string
  /** Minutes the person chose for this source; 0 follows their default. */
  every: number
  /** When its articles are read whole from their pages. */
  pages?: Pages
  /** The person's own service that gives their whole text, with {url} where the article's address goes. */
  textService?: string
  /** It is read through the server's proxy. */
  proxy?: boolean
  /** For a page without a feed: the part of it whose links are its articles. */
  list?: string
  /** For a page followed for what changes in it: the part watched, which is page, price or the path of a piece, and what it
   * says now. */
  watch?: string
  says?: string
  error?: string
  /** Its site wants a name and a password: Read has them, needs them, or has some that the site refuses. */
  login?: 'kept' | 'wanted' | 'refused'
  /** Articles in each of the last 8 weeks, oldest first, and those the person opened. */
  weeks?: number[]
  openedWeeks?: number[]
  articles30?: number
  opened30?: number
  /** When its newest article came out. */
  last?: string
  /** Its room in the five, from -2 to 2. */
  weight?: number
  care?: Care
  /** What the person chose for its list. */
  show?: ListShow
  /** Each new article is told to the devices the person allowed. */
  notify?: boolean
  /** How far its whole archive was read, when the person asked for it. */
  archive?: Archive
}
/** The older articles of a source: still looked for, all those the site gives, as many as are kept, or stopped by an
 * error. `articles` are all those here, since `oldest`; `left` are those known to be still to read. */
export type Archive = {
  state: 'reading' | 'done' | 'full' | 'stopped'
  error?: string
  articles: number
  left?: number
  oldest?: string
}
/** What the list of a source or a folder shows. */
export type ListShow = 'unread' | 'all' | 'read'
/** A folder with the ids of its sources, in order; without a name, those in none. */
export type Arranged = { folder: string; sources: string[] }
/** The name and password of a source's site. They only go to the server, which never gives them back. */
export type Login = { name: string; password: string }
/** When a source's articles are read whole from their pages, if its feed cuts them. */
export type Pages = 'opened' | 'always' | 'never'
/** The care group of a source: its fetch fails, it wrote nothing in 30 days, it is never opened, or it is loved. */
export type Care = 'broken' | 'quiet' | 'never' | 'noisy' | 'loved'
/** The whole of what a person follows. */
export type CareSummary = {
  all: number
  folders: number
  groups: Record<Care, number>
  /** The last 7 days: articles in, opened, and how many sources gave 80% of those opened. */
  week: { articles: number; opened: number; few: number }
}
/** One of the person's folders, and the sources without one that fit in it. */
export type FolderFor = { folder: string; sources: { id: string; name: string }[] }
/** What became of a broken source: it works, it works at a new address, or still not. */
export type Mended = 'works' | 'moved' | 'still'
/** What a source would bring, before following it. */
export type Preview = {
  url: string
  title: string
  siteUrl: string
  description?: string
  following: boolean
  /** Its feed does not answer now: its articles come once it does. */
  waiting?: boolean
  perDay: number
  minutes: number
  articles: { title: string; url: string; published?: string }[]
  folder?: string
  alike: string[]
  cites: { site: string; times: number }[]
  /** For a page without a feed: the parts of it that may be its articles, the most likely first, and the one shown. */
  list?: string
  /** The part followed already; it may not be on the page any more. */
  followed?: string
  lists?: PageList[]
  /** For a page looked at for what changes in it: what can be watched of it, the likeliest first, and the one proposed. */
  watch?: string
  parts?: PagePart[]
  /** Bluesky or Mastodon, when it is an account there: it may follow others. */
  network?: string
}
/** An address among many, and the source there, or the code of why there is none. */
export type Looked = {
  address: string
  url?: string
  title?: string
  siteUrl?: string
  folder?: string
  list?: string
  watch?: string
  proxy?: boolean
  perDay?: number
  latest?: string
  following?: boolean
  waiting?: boolean
  problem?: string
  network?: string
}
/** A few sources on a subject, chosen by hand, to start from. */
export type Starter = {
  id: string
  name: string
  sources: { title: string; url: string; siteUrl: string; lang: string; following?: boolean }[]
}
/** The accounts that one of Bluesky or Mastodon follows; `left` are those of networks without a feed. */
export type Follows = {
  network: string
  people: { name: string; handle: string; url: string; siteUrl: string; following: boolean }[]
  left: number
  more: boolean
}
/** A part of a page that can be watched, as Source.watch names it, and what it says now. */
export type PagePart = { watch: string; text: string }
export type PageList = {
  list: string
  count: number
  /** 0 when the page gives no dates. */
  perDay: number
  articles: { title: string; url: string; published?: string }[]
}
/** One change to many sources. */
export type SourcesChange =
  | { folder: string }
  | { every: number }
  | { weight: number }
  | { pages: Pages }
  | { textService: string }
  | { proxy: boolean }
  | { notify: boolean }
  | { archive: boolean }
  | { unfollow: true }
/** proxy says that the server has one, which each source may use. */
export type Fetching = { every: number; choices: number[]; proxy?: boolean }
/** The five of today: what chose them, and why the AI did not when it was asked to. */
/** One reason an article is a candidate for the five, said in words, with its weight in the choice. */
export type Signal = {
  kind: 'covered' | 'echo' | 'taste' | 'rule' | 'recent' | 'source' | 'only' | 'words' | 'about'
  text: string
  weight: number
}
/** An article of the five; skipped when it was marked read without being opened. */
export type Chosen = Item & { why: string; said?: boolean; skipped?: boolean; signals: Signal[] }
export type Today = {
  picks: Chosen[]
  by: 'rules' | 'ai' | 'agent'
  pickedAt: string
  note?: string
  /** The best few beyond the picks: the first takes the place of one refused. */
  upcoming: Chosen[]
  /** When there are fewer than five: what the person put off or left before its end. */
  waiting?: Item[]
  /** Articles of the last day, or of the days away, and from how many sources. */
  fresh: { articles: number; sources: number }
  /** The person is back after days away: the five are of all of them, and rest is how many others came in meanwhile. */
  away?: { since: string; until: string; days: number; rest: number }
}
/** What a front page draws from: an article fits when it comes from one of the places and is on the subject (says one of
 * the words, or is about it); with either, one of the two is enough. */
export type FrontDraws = {
  about: string
  words: string[]
  except: string[]
  sources: string[]
  folders: string[]
  collections: string[]
  either: boolean
}
/** A page like Today that the person made for a theme. */
export type Front = FrontDraws & { id: string; name: string }
/** It with its articles of the day; more says that there are others to ask for. */
export type FrontPage = Front & {
  picks: Chosen[]
  by: 'rules' | 'ai' | ''
  pickedAt: string
  note?: string
  more: boolean
}
/** What a front page would hold now; fits is how many unread articles of the last 30 days fit, and ai that the AI will
 * choose among them. */
export type FrontTrial = { picks: Chosen[]; fits: number; ai: boolean }
/** How the five are chosen: each signal's weight (0 off, 1 usual, 2 twice), what the corrections taught, the prompt. */
export type How = {
  signals: { kind: Signal['kind']; weight: number }[]
  learned: { sourceId: string; source: string; weight: number; more: number; less: number; effect: number }[]
  prompt: string
  ai: boolean
}

/** The five a request would choose now, without choosing them: now is whether an article is among today's already, and
 * leaving are those of today still to read that would go. */
export type TriedPicks = {
  picks: { id: number; title: string; source: string; why: string; now: boolean }[]
  leaving: { id: number; title: string; source: string }[]
}

/** What the person's corrections of the five suggest: more or fewer of a source, or a rule for a word they refuse. */
export type PickProposal = {
  key: string
  kind: 'source' | 'rule'
  sourceId?: string
  source?: string
  more?: boolean
  weight?: number
  word?: string
  count: number
}

/** A sender of newsletters found in the person's mailbox, with how often it writes. */
export type MailSender = {
  address: string
  name: string
  perWeek: number
  lastSubject: string
  lastAt?: string
  following: boolean
  sourceId?: string
  dismissed: boolean
}
/** The person's mailbox, read for newsletters; the password is never in it. */
export type Mail = {
  connected: boolean
  address?: string
  host?: string
  login?: string
  folder?: string
  mode?: 'senders' | 'folder'
  /** The address made for newsletters: who writes to it is followed by itself. */
  letters?: string
  checkedAt?: string
  problem?: string
  senders: MailSender[]
}
export type MailInput = {
  address: string
  host?: string
  login?: string
  password?: string
  folder?: string
  mode?: Mail['mode']
}
/** What is asked of the AI about words selected in a text. */
export type PassageAsk = { quote: string; do: 'explain' | 'translate' | 'ask'; question?: string }

/** An article in another language, whole when translated is total; by is the model. */
export type Translation = { title: string; content: string; translated: number; total: number; by: string }

/** A stretch of a text: in its old version only, in the new one only, or in both. */
export type ChangedPart = { text: string; change?: 'removed' | 'added' }

/** What an article says now against its old version from: the paragraphs that changed, each after same that did not. */
export type Changes = {
  versions: { id: number; since: string; until: string }[]
  from?: number
  title?: ChangedPart[]
  paragraphs: { same?: number; parts: ChangedPart[] }[]
}

export type Item = {
  id: number
  /** The sound made of an article: who says it, for how long, and at which second (at) each paragraph starts, by its place. */
  spoken?: { by: string; voice: string; seconds: number; marks: { place: number; at: number }[] }
  /** Why it is among the five of today, when it is. */
  why?: string
  /** The kind of signal why states, when the signals chose it (older: from before the days looked at, as little is new); and what each signal said of it. */
  reason?: Signal['kind'] | 'older'
  signals?: Signal[]
  /** The person's thumb on it: more like this, or less. */
  said?: boolean
  sourceId: string
  source: string
  url: string
  title: string
  author?: string
  summary: string
  /** Where the server gives the picture that stands for the article, when it has one. */
  picture?: string
  /** The player of the video the article is the page of. It is at YouTube: nothing asks for it before a press. */
  video?: string
  content?: string
  /** The content is from the article's own page, or has what is said in the episode; or its feed cut it and the page, or
   * the transcript, is to be read; the demo reads none. */
  page?: 'read' | 'said' | 'wanted' | 'demo'
  /** The whole text is from the person's own service, not from the article's page. */
  byService?: boolean
  /** Its own site says it is behind a paywall. Known once its page was read, or looked at for a rule. */
  paid?: boolean
  /** The podcast publishes what is said in the episode. */
  transcript?: boolean
  /** The model that wrote what is said, when the podcast did not publish it. */
  saidBy?: string
  /** Where the person stopped reading: a character of the plain text, where a paragraph starts. */
  place?: number
  published: string
  read: boolean
  /** Where it is: never opened, put off, started (opened, and not at its end), read, or skipped (read and never opened). */
  state?: State
  /** When it was read or skipped, and when the person last did anything with it. */
  readAt?: string
  touched?: string
  /** When what it says was last found changed, after it came out. */
  edited?: string
  /** The type of the file it came from, such as application/pdf: the file itself is at …/file. */
  file?: string
  enclosureUrl?: string
  enclosureType?: string
  /** How many seconds an episode lasts, when known; where the person stopped in it, to go on from; when they listened. */
  duration?: number
  position?: number
  listenedAt?: string
  minutes?: number
  /** How many of them are left in an article left halfway. */
  left?: number
  labels: string[]
  /** Those of labels the AI put on it. */
  aiLabels?: AILabel[]
  /** The id of its copy in the memory, when kept. */
  kept?: number
  /** The collection that copy was put in, one of labels. */
  keptIn?: string
  /** Put off to read later: when it comes back among the unread, or "someday" when there is time. */
  later?: string
  /** How many other sources write about the same news. */
  covered?: number
  /** Those articles, the newest first, where they have no row of their own. */
  versions?: Version[]
  /** The collection a rule put it in. */
  byRule?: string
  /** The kept article it follows up, when there is one. */
  echo?: { id: number; title: string }
  /** The names in it that lead somewhere, those it is about first; only on an article read on its own. */
  entities?: ItemName[]
  /** The contents a book gives of itself: at is the id of an element of content. Only on a book read on its own. */
  chapters?: BookChapter[]
}
/** Another article on the same news. */
export type Version = Pick<Item, 'id' | 'sourceId' | 'source' | 'title' | 'published' | 'read'>
export type BookChapter = { name: string; depth: number; at: string }
/** What a name is; empty when nobody knows. */
export type EntityKind = 'person' | 'org' | 'place' | 'topic' | ''
export type Entity = { id: number; kind: EntityKind; name: string }
export type EntityCount = Entity & { count: number }
/** A name of an article: as the article writes it, and how many other articles and kept things have it. */
export type ItemName = Entity & { written?: string; others: number }
/** In how many articles two names are together. */
export type Tie = { a: number; b: number; count: number }
/** The names most articles have; reading says that some articles are still to be read for names. */
export type Atlas = { names: EntityCount[]; ties: Tie[]; reading: boolean }
/** Everything on one name (OpenSpec: entities). */
export type NameOf = Entity & {
  /** The person said what it is. */
  sure?: boolean
  articles: number
  kept: number
  /** A sentence of an article that says who or what it is. */
  intro?: { text: string; itemId: number; source: string }
  beside: EntityCount[]
  ties: Tie[]
  marks: Mark[]
  memory: Kept[]
  /** The newest articles, each with the sentence that names it. */
  items: (Item & { saying?: string })[]
  sources: { id: string; title: string; count: number }[]
  /** Names that may be confused with it, and those the person says are the same. */
  like: EntityCount[]
  joined: Entity[]
}
/** Where the person is in an episode, as the player says it. */
export type Heard = { position: number; duration?: number; finished?: boolean }
/** Something the device keeps a copy of; the version changes with what is read. */
export type Copy = { id: number; version: string }
export type Show = 'unread' | 'all' | 'later' | 'listening' | 'episodes' | Shelf
/** The lists of the library: what the person touched, the last first; put off or started; read; never opened. */
export type Shelf = 'recent' | 'toread' | 'read' | 'new'
export type State = 'new' | 'later' | 'started' | 'read' | 'skipped'

/** Which end of a list comes first, by when the articles were published. */
export type Order = 'newest' | 'oldest' | 'own'

export type RuleWordsField = 'title' | 'text' | 'author' | 'any'
export type RuleKind = 'article' | 'podcast' | 'newsletter'
/** A condition of a rule: one of values is there, or none with not. Words in the text fields, ids in source, names in
 * folder, RuleKind in kind; in about the one value says in the person's words what an article is about, and the AI judges; longer and shorter compare minutes;
 * paid is that its own site says it is behind a paywall. */
export type RuleCondition =
  | { field: RuleWordsField | 'about' | 'source' | 'folder' | 'kind'; not?: boolean; values: string[] }
  | { field: 'longer' | 'shorter'; minutes: number }
  | { field: 'paid'; not?: boolean }
export type RuleUntil = 'tomorrow' | 'weekend' | 'someday'
export type RuleAction =
  { do: 'read' } | { do: 'keep' } | { do: 'queue' } | { do: 'label'; label: string } | { do: 'later'; until: RuleUntil }
/** What a rule says: an article that meets every condition of when gets every action of then. */
export type RuleBody = { when: RuleCondition[]; then: RuleAction[] }
/** waiting is how many articles the AI has still to read for it, or Read to look at the page of. */
export type Rule = RuleBody & { id: string; paused: boolean; hits: number; waiting?: number }
/** A rule written by the AI from a sentence, not kept; left is what the sentence asks for and the rule does not do. */
export type RuleDraft = { rule: RuleBody; left?: string }
/** What a rule would have taken: perDay counts it by day, today last; items are the newest few. */
export type RulePreview = {
  matches: number
  total: number
  unread: number
  perDay: number[]
  days: number
  items: Item[]
  /** The rule needs the AI: until asked, matches are the articles that meet its other conditions. */
  asks?: boolean
  /** How many of them the AI read, the newest; then matches and items are those it took. */
  asked?: number
  /** How many more may be behind a paywall: nobody looked at their pages yet. Asked, Read looks at the newest 10. */
  unseen?: number
}
/** A rule the reader proposes, from what is skipped: a word of a source that is never opened. */
export type Suggestion = { key: string; sourceId: string; source: string; word: string; skipped: number }
/** A collection the AI put an article in; temporary when the AI made it too and the person has not made it theirs. */
export type AILabel = { label: string; temporary?: boolean }
export type LabelCount = AILabel & {
  unread: number
  shared?: boolean
  /** The colour the person gave it. */
  hue?: Hue
  /** What it shows of itself, when asked for. */
  cover?: LabelCover
}
/** The pictures and the titles of the last things in a collection, and how many it holds. */
export type LabelCover = { pictures: string[]; titles: string[]; holds: number }
/** What a change to a collection did, and the name that takes it back. */
/** Articles, and kept things by their own id. */
export type About = { ids?: number[]; kept?: number[] }
/** Something in no collection: an article, by its id, what is kept, by its own, or both. */
export type Loose = { id?: number; kept?: number; title: string; source: string; published?: string }
/** Things that belong together, in a collection or in a new one, whose name may be empty. */
export type TidyGroup = { label: string; new?: boolean; things: Loose[] }
export type Tidy = { groups: TidyGroup[]; rest: Loose[] }
export type LabelChanged = { label: string; changed: number; undo?: string }
/** Where a collection is shared: whoever has the address reads it as a feed. */
export type LabelFeed = { url: string; whole: boolean; since: string }

export type Provider = 'anthropic' | 'openai' | 'gemini' | 'ollama' | 'compatible' | 'demo'
/** The AI the person set up. The key is never sent back: hasKey says whether one is saved. */
export type AIConfig = {
  provider: Provider | ''
  baseUrl: string
  model: string
  hasKey: boolean
  ready: boolean
  tag: boolean
  collect: boolean
  /** What makes the vectors: the external model's name, 'builtin' or 'words' (the search settings say more). */
  embed: string
}
/** The configuration the app sends: a key left out keeps the saved one, an empty key removes it. */

/** What the AI is told for a summary: the instructions in use, and Read's own. */
export type SummaryPrompt = { prompt: string; default: string; custom: boolean }
export type AIWait = { minutes: number; choices: number[] }
export type AIInput = {
  provider: Provider
  baseUrl: string
  model: string
  key?: string
  tag: boolean
  collect: boolean
}

/** What makes the vectors that search by meaning: the model inside Read, an external one, or words alone. */
export type SearchUse = 'builtin' | 'external' | 'words'
/** How many of the articles searched, or of the things kept, have vectors of the model yet. */
export type SearchProgress = { done: number; all: number }
export type SearchModel = {
  use: SearchUse
  /** The external model's name. */
  model?: string
  /** Not on the demo: where the external model answers, and whether a key is saved. */
  url?: string
  hasKey?: boolean
  /** The vectors' name: they are made again when it changes. */
  name: string
  articles: SearchProgress
  kept: SearchProgress
  /** How far back articles are searched by meaning; what is kept always is. */
  days: number
}
/** A key left out keeps the saved one for the same address; '' removes it. */
/** A service that listens or speaks, which the person set up. */
export type SoundService = {
  ready: boolean
  model?: string
  voice?: string
  host?: string
  url?: string
  hasKey?: boolean
}
/** What writes what is said in episodes, and what says articles. */
export type SoundServices = Record<'write' | 'speak', SoundService>
export type SoundInput = Partial<
  Record<keyof SoundServices, { url: string; model: string; voice?: string; key?: string }>
>
/** What is said in an episode: written, being written (done of seconds), failed with why, or none; by is the model that
 * would write it and host where the sound would go. The sound of an article, the same: made, being made, of characters. */
export type SoundWork = {
  state: 'none' | 'writing' | 'making' | 'failed' | 'written' | 'made'
  characters?: number
  voice?: string
  seconds?: number
  done?: number
  by?: string
  host?: string
  problem?: string
  why?: string
}
export type SearchInput = { use: SearchUse; url?: string; model?: string; key?: string }
/** What trying a model found: it answers (or makes vectors of dims numbers), or the problem. */
export type Tried = { ok: boolean; model: string; answer?: string; dims?: number; problem?: string; why?: string }
/** An article an answer cites, by its number in the answer. */
export type Cited = { n: number; id: number; title: string; source: string; url: string }

/** What Explore shows: an unread article from a source seldom opened, and a few for each folder ('' for the sources in
 * none). */
export type Explore = { unusual?: Item; shelves: { folder: string; items: Item[] }[] }

/** A place kept at hand in the sidebar. Ref is the id of a source or a watcher, the name of a folder or a collection. */
export type Pin = { kind: 'source' | 'folder' | 'label' | 'watcher'; ref: string; name: string }

/** One news in the edition: its newest article and the same news from other sources. Story is 0 for an article
 * that no other source covered. */
export type EditionStory = { story?: number; lead: Item; also: Item[]; sources: number }
/** A highlight in something kept, with the note beside it. */
/** How soon a highlight comes back. */
export type Again = 'soon' | 'later' | 'never'
export type Mark = {
  id: number
  quote: string
  at: number
  note?: string
  createdAt: string
  keptId: number
  title?: string
  /** What to ask the person before showing it again: a question, or the words of the quote to hide, by their place. */
  question?: string
  hide?: number[]
}
/** A new article that follows up something kept. */
export type Echo = { kept: { id: number; title: string }; item: Item; foundAt: string }

/** Something kept for good: a copy of an article, its category and note, and the person's highlights. */
/** The page of something kept that the person shares. */
export type SharedPage = { url: string; since: string }
export type Kept = {
  id: number
  itemId?: number
  url: string
  title: string
  author?: string
  source: string
  /** Absent when the page does not say. */
  published?: string
  /** A web page whose text could not be read: its title and address alone. */
  linkOnly?: boolean
  /** A book, or another thing without an address, brought in: its text is what was highlighted in it. */
  onlyHighlights?: boolean
  /** Its text has not been read from its page yet, and will be. */
  waiting?: boolean
  /** Only on something read on its own. */
  content?: string
  category: string
  /** All it is in: its category, and those its article was put in. */
  collections: string[]
  placedBy?: '' | 'rule' | 'ai'
  note?: string
  keptAt: string
  /** Every highlight when read on its own; in a list, the first. */
  marks: Mark[]
  markCount: number
  noteCount: number
  /** The player of the video it is the page of, and its still picture; only on something read on its own. */
  video?: string
  picture?: string
  /** Where its highlights and notes are shared; only on something read on its own. */
  page?: SharedPage
}
/** What a file of another app holds, and how much of it is new. */
export type Imported = {
  from: string
  found: number
  added: number
  withText: number
  /** Those with no web address, and no text or file to keep in its place. */
  skipped: number
  /** Articles of a Reader library that only passed through its feeds, and are left out. */
  feed: number
  /** Those of a Reader library that were still to read there, and go under Later. */
  later: number
  /** All the kept things whose text is still to be read. */
  waiting: number
  /** Things without an address, such as books, with what was highlighted in them. */
  books: number
  booksAdded: number
  highlightsAdded: number
}
export type Category = {
  path: string
  n: number
  /** The title of what came last in a category at the top, and its picture. */
  last?: string
  picture?: string
}
/** What a person knows of a subject: what they kept about it, their highlights and notes, where and when they kept
 * it, and what is new about it. With an AI and when asked, a short answer from what was kept, citing it. */
export type Dossier = {
  subject: string
  kept: Kept[]
  /** Highlights in what was kept, those with the subject's words first, then those with a note. */
  quotes: Mark[]
  categories: Category[]
  counts: { kept: number; quotes: number; notes: number }
  first?: string
  last?: string
  fresh: Item[]
  /** An answer can be asked for. */
  ai: boolean
  answer?: string
  cited?: { n: number; id: number; title: string; source: string }[]
}
/** A standing question over what arrives: words as search finds them, or an entity. */
export type Watcher = {
  id: string
  name: string
  words: string
  entityId?: number
  hook?: string
  notify: boolean
  new: number
  /** It looks for articles on the whole web too. */
  web?: boolean
  /** The language to look in first. */
  lang?: string
  /** When it last looked there, and the code of what went wrong. */
  webAt?: string
  webProblem?: string
  /** It is looking there now, or is about to. */
  webNow?: boolean
}
/** What a watcher is made of; changing one keeps what is not named. */
export type WatcherFields = Partial<Pick<Watcher, 'name' | 'words' | 'entityId' | 'hook' | 'notify' | 'web' | 'lang'>>
/** A browser allowed to be notified; here is this one. problem is why the last notification did not go through. */
export type Device = { id: string; name: string; allowedAt: string; sentAt?: string; problem?: string; here?: boolean }
/** A subject kept out of the lists for a while: words as search finds them, when it ends (never, without until) and how
 * many articles it hides now. */
export type Mute = { id: string; words: string; until?: string; hidden: number }
export type MuteFor = 'day' | 'week' | 'month' | 'always'
/** What arrived unread since the last finished edition, the news most sources cover first; more counts the rest. */
export type Edition = { since: string; stories: EditionStory[]; more: number }

/**
 * A token for a script, the CLI or an agent, or, with app, the password of another RSS app. Its secret is shown once,
 * when it is made.
 */
export type Token = { id: string; name: string; created: string; used?: string; app?: boolean }

/** A refusal of the server: a code for the app and a sentence for the person. */
export class Refusal extends Error {
  readonly status: number
  readonly code: string
  /** The address it is about, when it may not be the one asked for. */
  readonly url?: string
  /** The network that gives no feed, with the code closed_site. */
  readonly network?: string
  constructor(status: number, code: string, message: string, url?: string, network?: string) {
    super(message)
    this.status = status
    this.code = code
    this.url = url
    this.network = network
  }
}

export type StatsPeriod = '7' | '30' | '365' | 'all'
export type StatsTotals = { arrived: number; opened: number; kept: number; minutes: number }
export type StatsDay = StatsTotals & { date: string; memory: number }
export type StatsUse = { name: string; requests: number; tokensIn: number; tokensOut: number; cost?: number }
export type Price = { in: number; out: number }
export type InsightKind = keyof Words['stats']['insights']
/** Something Read noticed by counting: its kind, and the numbers that say it. */
export type Insight = {
  kind: InsightKind
  n?: number
  count?: number
  percent?: number
  name?: string
  from?: number
  until?: number
}
/** Everything counted over a period, in the person's days. */
export type Stats = {
  period: StatsPeriod
  from: string
  to: string
  since?: string
  totals: StatsTotals
  before?: StatsTotals
  days: StatsDay[]
  /** Articles opened, by day of the week (Monday first) and hour. */
  week: number[][]
  five: { chosen: number; opened: number; days: number; more: number; less: number }
  sources: {
    all: number
    top: { id: string; name: string; arrived: number; opened: number; minutes: number }[]
    broken: number
    quiet: number
    never: number
    loved: number
    loud: number
  }
  memory: {
    all: number
    subjects: { category: string; count: number; fresh: number }[]
    highlights: number
    notes: number
    fresh: number
    echoes: number
  }
  asked: {
    searches: Record<string, number>
    questions: Record<string, number>
    memory: Record<string, number>
    tools: { name: string; count: number }[]
    calls: number
  }
  mail: { newsletters: number; letters: number }
  opentodo: { linked: boolean; sent: number; done: number }
  ai: {
    ready: boolean
    requests: number
    tokensIn: number
    tokensOut: number
    tasks: StatsUse[]
    models: StatsUse[]
    prices: Record<string, Price>
    cost?: number
  }
  server: { bytes: number; grew: number; grewSince?: string; fetches: number; failed: number }
  insights: Insight[]
}

/** What a card of a table is: an article or a highlight laid there, a note, or a heading the person wrote. */
export type TableCard = {
  id: string
  kind: 'article' | 'quote' | 'note' | 'heading'
  x: number
  y: number
  z: number
  hue?: NoteHue
  words: string
  /** What it is of, each missing once it is gone: the card keeps its own copy. */
  itemId?: number
  keptId?: number
  markId?: number
  title?: string
  author?: string
  source?: string
  url?: string
  published?: string
  picture?: string
  note?: string
  /** Taken off the table, and there only for the text or to be put back. */
  off?: boolean
}
export type NoteHue = 'yellow' | 'green' | 'blue' | 'pink' | 'violet'
export type TableLink = { from: string; to: string; says?: string }
/** A piece of a table's text: words of the person, or a card. */
export type TableBlock = { words?: string; card?: string }
export type Table = {
  id: string
  name: string
  page: TableBlock[]
  /** The text is written over the one with this number. */
  pageN: number
  changed: string
  cards: TableCard[]
  links: TableLink[]
  /** The cards that belong together, by where they lie and how they are linked, in the order they are read. */
  groups: string[][]
}
/** A table in the list of them; the dots are its cards. */
export type TableSeen = Pick<Table, 'id' | 'name' | 'changed'> & {
  /** What tells one without a name from the others. */
  about?: string
  cards: number
  written: boolean
  dots: Pick<TableCard, 'x' | 'y' | 'kind' | 'hue'>[]
}
export type CardChange = { id: string } & Partial<Pick<TableCard, 'kind' | 'x' | 'y' | 'z' | 'words' | 'off'>> & {
    hue?: NoteHue | ''
  }
export type TableChange = {
  name?: string
  page?: TableBlock[]
  pageN?: number
  cards?: CardChange[]
  links?: TableLink[]
  unlink?: TableLink[]
}
/** What to lay on a table. */
export type ToLay = {
  items?: number[]
  kept?: number[]
  marks?: number[]
  collection?: string
  /** The highlights of what is laid too. */
  highlights?: boolean
  /** The highlights of an article already there. */
  of?: string
  at?: { x: number; y: number }
}
type Placed = { id: string; x: number; y: number }

async function call<T>(
  method: string,
  path: string,
  body?: unknown,
  raw?: string | Blob | FormData,
  more?: Record<string, string>,
  keepalive?: boolean,
  signal?: AbortSignal,
): Promise<T> {
  const headers: Record<string, string> = { Accept: 'application/json', ...more }
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  // The browser writes a form's own, with what parts it.
  if (raw !== undefined && !(raw instanceof FormData))
    headers['Content-Type'] = typeof raw === 'string' ? 'text/xml' : 'application/octet-stream'
  let r: Response
  try {
    r = await fetch(path, {
      method,
      headers,
      body: raw ?? (body === undefined ? undefined : JSON.stringify(body)),
      ...(keepalive && { keepalive }),
      ...(signal && { signal }),
    })
  } catch {
    heard()
    throw new Refusal(0, 'offline', '')
  }
  heard(r)
  if (r.status === 204) return undefined as T
  const json = (await r.json().catch(() => ({}))) as {
    error?: { code: string; message: string; url?: string; network?: string }
  }
  if (!r.ok) {
    const e = json.error
    throw new Refusal(r.status, e?.code ?? 'internal', e?.message ?? '', e?.url, e?.network)
  }
  return json as T
}

/** A site to follow, found on the web: url is its feed, by the sites that recommend it. */
export type FoundSite = {
  url: string
  title: string
  siteUrl: string
  description?: string
  perDay: number
  articles: { title: string; url: string; published?: string }[]
  by: string[]
}

/** The search engine that finds new sites: the owner's, with their key, or their own SearXNG. */
export type EngineId = 'tavily' | 'brave' | 'exa' | 'searxng'
export type Engine = { engine: EngineId | ''; url?: string; hasKey: boolean; ready: boolean }
export type EngineInput = { engine: EngineId; url?: string; key?: string }

/** Asks for something that comes a line at a time, and calls onLine with each until the one that says it is done. */
async function lines<T extends { done?: boolean }>(
  path: string,
  body: unknown,
  onLine: (line: T) => void,
  signal: AbortSignal,
) {
  let r: Response
  try {
    r = await fetch(path, {
      method: 'POST',
      headers: { Accept: 'application/x-ndjson, application/json', 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
      signal,
    })
  } catch {
    if (!signal.aborted) heard()
    throw new Refusal(0, 'offline', '')
  }
  heard(r)
  if (!r.ok || !r.body) {
    const { error } = (await r.json().catch(() => ({}))) as { error?: { code: string; message: string } }
    throw new Refusal(r.status, error?.code ?? 'internal', error?.message ?? '')
  }
  const reader = r.body.pipeThrough(new TextDecoderStream()).getReader()
  try {
    for (let rest = ''; ;) {
      const { value, done } = await reader.read()
      if (done) break
      const whole = (rest + value).split('\n')
      rest = whole.pop() ?? ''
      for (const line of whole) {
        const said = JSON.parse(line) as T
        if (said.done) return
        onLine(said)
      }
    }
  } catch {
    // Cut in the middle: what was found stays.
  }
  throw new Refusal(0, 'offline', '')
}

/** Searches the web for sites about a subject, and calls onSite with each as it is found. */
const discover = (about: string, lang: string, onSite: (site: FoundSite) => void, signal: AbortSignal) =>
  lines<{ site?: FoundSite; done?: boolean }>(
    '/api/v1/discover',
    { about, lang },
    (l) => l.site && onSite(l.site),
    signal,
  )

/** Looks at everything a text has in it: how many there are, how many are left out and whether it is the list of another app, then each as it is known. */
const lookAtMany = (
  text: string,
  /** How many addresses were looked at before. */
  from: number,
  onTotal: (total: number, left: number, listed: boolean) => void,
  onSource: (s: Looked) => void,
  signal: AbortSignal,
) =>
  lines<{ total?: number; left?: number; listed?: boolean; source?: Looked; done?: boolean }>(
    '/api/v1/sources/look',
    { text, from: from || undefined },
    (l) => (l.source ? onSource(l.source) : onTotal(l.total ?? 0, l.left ?? 0, !!l.listed)),
    signal,
  )

/** Whether Read asks somewhere for the source: not of what the person saved, nor of what the watchers found on the web. */
export const fetched = (s: Source) => s.url !== 'saved:' && s.url !== 'web:'

const appLanguage = () => document.documentElement.lang || 'en'

export const pause = (ms: number) => new Promise((done) => setTimeout(done, ms))

/**
 * Asks for something the AI makes, which on a slow model takes longer than browsers and proxies wait. The server answers
 * 202 while it works, and the same request again waits for the same work, also after the phone slept or the network went.
 */
async function patient<T>(method: string, path: string, body?: unknown): Promise<T> {
  for (let started = false, lost = 0; ;) {
    try {
      const r = await call<T & { waiting?: unknown }>(method, path, body, undefined, { Prefer: 'respond-async' })
      if (r?.waiting !== true) return r // an import's own says how many texts wait
      started = true
      lost = 0
    } catch (err) {
      const gone = err instanceof Refusal && (err.status === 0 || err.status === 502 || err.status === 504)
      if (!gone || err.code === 'ai_slow' || err.code === 'ai_failed' || !started || ++lost > 10) throw err
      await pause(3000)
    }
  }
}

/** What a person chose to happen between Read and their OpenTodo. */
export type OTDMoment = 'later' | 'five' | 'kept'
export type OTDChoices = {
  moments: OTDMoment[]
  shape: 'each' | 'day' | 'week'
  link: 'read' | 'original'
  project: string
  projectName: string
  labels: string[]
  back: boolean
  forth: boolean
  lang: string
}
export type OTDPassage = {
  item: number
  title: string
  source: string
  kind: 'sent' | 'opentodo' | 'read'
  at: string
  task?: string
}
export type OTDView = {
  linked: boolean
  url?: string
  account?: string
  choices: OTDChoices
  checkedAt?: string
  problem?: string
  sent: number
  open: number
  passages: OTDPassage[]
}
export type OTDNamed = { id: string; name: string }
export type OTDTried = {
  ok: boolean
  account?: string
  projects?: OTDNamed[]
  labels?: OTDNamed[]
  problem?: string
  why?: 'address' | 'token' | 'readonly' | 'unreachable'
}
export type OTDItem = {
  sent: boolean
  linked: boolean
  task?: string
  digest?: string
  closed?: string
  project?: string
}
/** One of the person's other apps of the family, OpenTodo first. */
export type FamilyApp = { app: string; url: string }
export type OTDDone = { sent: number; doneHere: number; doneThere: number; problem?: string }

/** Another service what is kept goes to by itself: Notion, a folder of files, or an address of one's own. */
export type ServiceName = 'notion' | 'folder' | 'hook'
export type ServiceChoices = { what: 'all' | 'marked'; text: boolean; lang?: string }
export type ServiceWhy = 'token' | 'rights' | 'address' | 'private' | 'place' | 'busy' | 'unreachable'
export type ServiceView = {
  name: ServiceName
  connected: boolean
  account?: string
  address?: string
  choices?: ServiceChoices
  sent: number
  waiting: number
  refused: { id: number; title: string; why: string }[]
  checkedAt?: string
  why?: ServiceWhy
  problem?: string
}
export type ServiceInput = {
  address?: string
  user?: string
  secret?: string
  /** Of Notion: the page the database goes in, or "workspace". */
  page?: string
  before?: boolean
  choices?: ServiceChoices
}
export type ServiceTried = {
  ok: boolean
  account?: string
  pages?: { id: string; title: string }[]
  why?: ServiceWhy
  problem?: string
}

const feedPath = (label: string) => `/api/v1/labels/${encodeURIComponent(label)}/feed`

/** The map of the articles: each near those that say much the same, and the themes they make. */
export type Galaxy = {
  /** "making" while the first map is drawn, "few" when there are not yet needs articles. */
  state: 'ready' | 'making' | 'few'
  made?: string
  needs?: number
  themes: GalaxyTheme[]
  stars: GalaxyStar[]
}

export type GalaxyTheme = {
  id: number
  /** The larger theme it is part of, or -1. */
  parent: number
  names: string[]
  articles: number
  unread: number
  kept: number
  /** Its articles by week, the oldest first. */
  weeks: number[]
}

export type GalaxyStar = {
  /** The article's id, or minus the id of a kept thing whose article is gone. */
  id: number
  kept?: number
  title: string
  source: string
  published: string
  read?: boolean
  later?: boolean
  /** None for what was kept from elsewhere. */
  sourceId?: string
  collections?: string[]
  x: number
  y: number
  theme: number
  part: number
  near: number[]
}

/** The map of the sources: each is a world of its articles, near those that write about the same. */
export type Worlds = {
  state: Galaxy['state']
  made?: string
  sources: World[]
  leaning: Leaning[]
  /** Read's own selections on subjects the sources hardly write about, out of the map. */
  far: { id: string; name: string; x: number; y: number }[]
}
export type World = {
  id: string
  name: string
  folder: string
  x: number
  y: number
  /** How far its edge is from its middle. */
  size: number
  articles: number
  /** What it writes about most, by the themes of the map. */
  themes: { id: number; names: string[]; articles: number }[]
  /** Those that write about the same, the most alike first, with the themes they share. */
  like: { id: string; name: string; close: number; themes: number[] }[]
  /** Its articles of the last 30 days, and those of them on news another source had too. */
  recent: number
  elsewhere: number
  /** Those that had a good part of its news, with how much. */
  same: { id: string; name: string; articles: number }[]
}
/** A collection, or some themes, that one or two sources write about, or none any more. */
export type Leaning = {
  themes: number[]
  collection?: string
  names: string[]
  articles: number
  kept: number
  sources: { id: string; name: string }[]
}

/** What names a list of articles. */
export type Listed = {
  show: Show
  source?: string
  folder?: string
  label?: string
  entity?: Entity
  watcher?: Watcher
  q?: string
  /** The month it begins with, as 2026-03, in the person's own time. */
  month?: string
  order?: Order
}
/** A month a list has something of. */
export type Month = { month: string; articles: number }

const timezone = () => Intl.DateTimeFormat().resolvedOptions().timeZone

function listed(p: Listed): URLSearchParams {
  const q = new URLSearchParams({ show: p.show })
  if (p.source) q.set('source', p.source)
  if (p.folder) q.set('folder', p.folder)
  if (p.label) q.set('label', p.label)
  if (p.entity) q.set('entity', String(p.entity.id))
  if (p.watcher) q.set('watcher', p.watcher.id)
  if (p.q) q.set('q', p.q)
  // Without an order, the one remembered for the source or the folder.
  const order = p.order ?? (p.source || p.folder ? 'chosen' : undefined)
  if (order) q.set('order', order)
  if (p.month) {
    q.set('month', p.month)
    q.set('timezone', timezone())
  }
  return q
}

const tableAt = (id: string) => `/api/v1/tables/${encodeURIComponent(id)}`
export const tableTextAt = (id: string, lang: string) => `${tableAt(id)}/text?lang=${lang}`
/** One thing to do in the time a person has. */
export type Piece = {
  item: Item
  as: 'read' | 'listen'
  minutes: number
  /** How many minutes are left of it, when only a part is for now. */
  of?: number
  /** A part of it makes sense. */
  long?: boolean
  why: 'begun' | 'lined' | 'later' | 'today' | 'new'
}
/** What fits in the time there is, and others that could take the place of a piece. */
export type Fits = {
  minutes: number
  takes: number
  pieces: Piece[]
  others: Piece[]
}

export const api = {
  status: () => call<Status>('GET', '/api/v1/status'),
  setup: (code: string, name: string, email: string, password: string) =>
    call<{ me: Person }>('POST', '/api/v1/setup', { code, name, email, password }),
  signIn: (email: string, password: string) => call<{ me: Person }>('POST', '/api/v1/signin', { email, password }),
  signOut: () => call<void>('POST', '/api/v1/signout'),
  connectSSO: (password: string) => call<{ url: string }>('POST', '/api/v1/oidc/connect', { password }),
  disconnectSSO: (password: string) => call<{ me: Person }>('POST', '/api/v1/oidc/disconnect', { password }),
  demo: () => call<{ me: Person }>('POST', '/api/v1/demo'),
  password: (old: string, next: string) => call<void>('POST', '/api/v1/password', { old, new: next }),
  rename: (name: string) => call<{ me: Person }>('PATCH', '/api/v1/me', { name }),
  changeEmail: (email: string, password: string) =>
    call<{ me: Person }>('PUT', '/api/v1/me/email', { email, password }),
  setFace: (face: Drawn) => call<{ me: Person }>('PUT', '/api/v1/me/face', face),
  setPicture: (jpeg: Blob) => call<{ me: Person }>('PUT', '/api/v1/me/picture', undefined, jpeg),
  appearance: () => call<Appearance>('GET', '/api/v1/appearance'),
  setAppearance: (change: AppearanceChange) => call<Appearance>('PATCH', '/api/v1/appearance', change),
  addTheme: (theme: ThemeDocument, use: boolean) =>
    call<Appearance & { id: string }>('POST', '/api/v1/appearance/themes', { theme, use }),
  removeTheme: (id: string) =>
    call<Appearance>('DELETE', `/api/v1/appearance/themes/${encodeURIComponent(id.replace(/^user:/, ''))}`),
  sources: () =>
    call<{ sources: Source[]; care?: CareSummary; later?: number; shows?: Record<string, ListShow> }>(
      'GET',
      '/api/v1/sources',
    ),
  /** The person's own order of the folders and of the sources in each; none is by name again. */
  arrange: (folders: Arranged[]) => call<{ sources: Source[] }>('PUT', '/api/v1/sources/order', { folders }),
  mendSource: (id: string) => call<{ outcome: Mended; url: string }>('POST', `/api/v1/sources/${id}/mend`),
  foldersForLoose: () => call<{ folders: FolderFor[] }>('GET', '/api/v1/sources/folders'),
  changeSources: (ids: string[], change: SourcesChange) =>
    call<{ sources: Source[]; care: CareSummary }>('POST', '/api/v1/sources/bulk', { ids, ...change }),
  otd: () => call<OTDView>('GET', '/api/v1/opentodo'),
  otdTry: (url: string, token?: string) => call<OTDTried>('POST', '/api/v1/opentodo/try', { url, token }),
  otdLink: (url: string, token: string | undefined, choices: OTDChoices) =>
    call<OTDView>('PUT', '/api/v1/opentodo', { url, token, choices }),
  otdUnlink: () => call<void>('DELETE', '/api/v1/opentodo'),
  otdProjects: () => call<OTDTried>('GET', '/api/v1/opentodo/projects'),
  otdChoose: (choices: OTDChoices) => call<OTDChoices>('PUT', '/api/v1/opentodo/choices', choices),
  otdSync: () => call<OTDDone>('POST', '/api/v1/opentodo/sync'),
  services: () => call<{ services: ServiceView[] }>('GET', '/api/v1/services'),
  tryService: (name: ServiceName, s: ServiceInput) => call<ServiceTried>('POST', `/api/v1/services/${name}/try`, s),
  connectService: (name: ServiceName, s: ServiceInput) => call<ServiceView>('PUT', `/api/v1/services/${name}`, s),
  disconnectService: (name: ServiceName) => call<void>('DELETE', `/api/v1/services/${name}`),
  chooseService: (name: ServiceName, c: Partial<ServiceChoices>) =>
    call<ServiceView>('PUT', `/api/v1/services/${name}/choices`, c),
  sendToService: (name: ServiceName) => call<ServiceView>('POST', `/api/v1/services/${name}/send`),
  yourApps: () => call<{ apps: FamilyApp[] }>('GET', '/api/v1/opentodo/apps'),
  otdItem: (id: number) => call<OTDItem>('GET', `/api/v1/items/${id}/opentodo`),
  otdSend: (id: number) => call<OTDItem>('POST', `/api/v1/items/${id}/opentodo`),
  mail: () => call<Mail>('GET', '/api/v1/mail'),
  connectMail: (m: MailInput) => call<Mail>('PUT', '/api/v1/mail', m),
  disconnectMail: () => call<Mail>('DELETE', '/api/v1/mail'),
  mailServer: (address: string) =>
    call<{ host: string }>('GET', `/api/v1/mail/server?address=${encodeURIComponent(address)}`),
  mailAddress: (on: boolean) => call<Mail>(on ? 'POST' : 'DELETE', '/api/v1/mail/address'),
  mailSenders: (follow: string[], dismiss: string[], folder: string) =>
    call<Mail>('POST', '/api/v1/mail/senders', { follow, dismiss, folder }),
  /** What an address would bring; with watch or words, what can be watched of a page. */
  previewSource: (url: string, login?: Login, look?: { watch: 'page' } | { words: string }) =>
    call<{ preview: Preview }>('POST', '/api/v1/sources/preview', { url, login, ...look }),
  lookAtMany,
  followMany: (sources: Pick<Looked, 'url' | 'title' | 'siteUrl' | 'folder' | 'list' | 'watch' | 'proxy'>[]) =>
    call<{ added: number; skipped: number; full: boolean }>('POST', '/api/v1/sources/many', { sources }),
  starters: (lang: string) =>
    call<{ subjects: Starter[] }>('GET', `/api/v1/sources/starters?lang=${encodeURIComponent(lang)}`),
  follows: (account: string) => call<Follows>('GET', `/api/v1/sources/follows?account=${encodeURIComponent(account)}`),
  followFollows: (account: string, only: string[], folder: string) =>
    call<{ added: number }>('POST', '/api/v1/sources/follows', { account, only, folder }),
  addSource: (url: string, folder: string, list?: string, login?: Login, watch?: string, notify?: boolean) =>
    call<{ source: Source }>('POST', '/api/v1/sources', {
      url,
      folder,
      list,
      login,
      watch,
      notify: notify || undefined,
    }),
  setLogin: (id: string, login: Login) =>
    call<{ sources: Source[]; care: CareSummary }>('PUT', `/api/v1/sources/${encodeURIComponent(id)}/login`, login),
  forgetLogin: (id: string) =>
    call<{ sources: Source[]; care: CareSummary }>('DELETE', `/api/v1/sources/${encodeURIComponent(id)}/login`),
  renameSource: (id: string, name: string, folder: string) =>
    call<void>('PATCH', `/api/v1/sources/${encodeURIComponent(id)}`, { name, folder }),
  removeSource: (id: string) => call<void>('DELETE', `/api/v1/sources/${encodeURIComponent(id)}`),
  fetching: () => call<Fetching>('GET', '/api/v1/fetching'),
  setFetching: (every: number) => call<Fetching>('PUT', '/api/v1/fetching', { every }),
  chooseEvery: (id: string, every: number) =>
    call<{ sources: Source[] }>('PUT', `/api/v1/sources/${encodeURIComponent(id)}/every`, { every }),
  refreshAll: () => call<{ due: number }>('POST', '/api/v1/sources/refresh'),
  refreshSource: (id: string) =>
    call<{ sources: Source[] }>('POST', `/api/v1/sources/${encodeURIComponent(id)}/refresh`),
  items: (p: Listed & { before?: string }) => {
    const q = listed(p)
    if (p.before) q.set('before', p.before)
    return call<{ items: Item[]; next?: string; order: Order; upTo: number }>('GET', `/api/v1/items?${q}`)
  },
  /** The months a list has articles of, the last first: by when they were touched, in the lists that go by it. */
  months: (p: Listed) => {
    const q = listed({ ...p, month: undefined, order: undefined })
    q.delete('order')
    q.set('timezone', timezone())
    return call<{ months: Month[] }>('GET', `/api/v1/items/months?${q}`)
  },
  /** The ids of all there is in a list, also what is not on the screen: 5000 at most. */
  itemIds: (p: Listed) => call<{ ids: number[] }>('GET', `/api/v1/items/ids?${listed(p)}`),
  /** One change to many articles; undo takes it back. Without until, what is put off waits for the person's time. */
  bulk: (p: {
    ids?: number[]
    /** Kept things by their own id, to file them or take them out of the memory. */
    kept?: number[]
    do: 'read' | 'new' | 'later' | 'skip' | 'keep' | 'label' | 'unlabel' | 'forget'
    until?: string
    label?: string
  }) => call<{ changed: number; kept?: Record<number, number>; undo?: string }>('POST', '/api/v1/items/bulk', p),
  /** The collections where these belong, by what is in each, best first. */
  suggested: ({ ids = [], kept = [] }: About) =>
    call<{ labels: string[] }>('GET', `/api/v1/labels/suggested?ids=${ids.slice(0, 50)}&kept=${kept.slice(0, 50)}`),
  /** What was kept or put off and never filed, in groups that belong together. */
  tidy: () => call<Tidy>('GET', '/api/v1/tidy'),
  undoBulk: (undo: string) => call<void>('POST', '/api/v1/items/bulk/undo', { undo }),
  /** Remembers the order of the list of a source or a folder. */
  setListOrder: (p: { source?: string; folder?: string; order?: Order; show?: ListShow }) =>
    call<void>('PUT', '/api/v1/items/order', p),
  /** What this device keeps to read without a network, most wanted first. */
  offline: () => call<{ articles: Copy[]; kept: Copy[]; sources: string[] }>('GET', '/api/v1/offline'),
  item: (id: number) => call<{ item: Item }>('GET', `/api/v1/items/${id}`),
  /** Reads the whole text of an article from its page. */
  itemPage: (id: number) => call<{ item: Item }>('POST', `/api/v1/items/${id}/page`),
  /** Goes back to the text its feed gave. */
  itemFeed: (id: number) => call<{ item: Item }>('DELETE', `/api/v1/items/${id}/page`),
  /** An article fetched ahead, to read it offline: it does not count as opened. */
  itemAhead: (id: number) =>
    call<{ item: Item }>('GET', `/api/v1/items/${id}`, undefined, undefined, { Purpose: 'prefetch' }),
  /** Tells where the person stopped reading, also while the page closes. */
  setPlace: (id: number, place: number) =>
    call<void>('PATCH', `/api/v1/items/${id}`, { place }, undefined, undefined, true),
  setItem: (
    id: number,
    state: {
      read?: boolean
      later?: string
      state?: Exclude<State, 'later'>
      place?: number
      position?: number
    },
  ) => call<void>('PATCH', `/api/v1/items/${id}`, state),
  /** Tells where the person is in an episode, also while the page closes. */
  hear: (id: number, heard: Heard) => call<void>('PATCH', `/api/v1/items/${id}`, heard, undefined, undefined, true),
  /** Marks every article read, or with episodes every episode heard, of what is given. */
  markRead: (p: { source?: string; folder?: string; episodes?: boolean; upTo: number }) =>
    call<{ marked: number }>('POST', '/api/v1/items/read', p),
  label: (id: number, label: string, on: boolean) =>
    call<void>(on ? 'PUT' : 'DELETE', `/api/v1/items/${id}/labels/${encodeURIComponent(label)}`),
  removeAILabels: (id: number) => call<{ removed: number }>('DELETE', `/api/v1/items/${id}/ai-labels`),
  keepLabel: (label: string) => call<void>('POST', `/api/v1/labels/${encodeURIComponent(label)}/keep`),
  labelFeed: (label: string) => call<{ feed: LabelFeed | null }>('GET', feedPath(label)),
  /** Shares a collection, or changes what its feed has. */
  shareLabel: (label: string, whole?: boolean) => call<{ feed: LabelFeed }>('PUT', feedPath(label), { whole }),
  renewLabelFeed: (label: string) => call<{ feed: LabelFeed }>('POST', `${feedPath(label)}/renew`),
  unshareLabel: (label: string) => call<void>('DELETE', feedPath(label)),
  labels: (covers = false) =>
    call<{ labels: LabelCount[] }>('GET', covers ? '/api/v1/labels?covers=true' : '/api/v1/labels'),
  makeLabel: (label: string, hue?: Hue) => call<{ label: string }>('POST', '/api/v1/labels', { label, hue }),
  /** Another whole name, with which it goes inside another, or joins the one that has it; or another colour, '' for that
   * of its name. */
  changeLabel: (label: string, c: { to?: string; merge?: boolean; hue?: Hue | '' }) =>
    call<LabelChanged>('PATCH', `/api/v1/labels/${encodeURIComponent(label)}`, c),
  removeLabel: (label: string) => call<LabelChanged>('DELETE', `/api/v1/labels/${encodeURIComponent(label)}`),
  orderLabels: (labels: string[]) => call<{ labels: LabelCount[] }>('PUT', '/api/v1/labels', { labels }),
  entities: () => call<{ entities: EntityCount[] }>('GET', '/api/v1/entities'),
  /** ai says whether there is one to write rules from a sentence and to judge what articles are about. */
  rules: () => call<{ rules: Rule[]; ai?: boolean }>('GET', '/api/v1/rules'),
  draftRule: (text: string) => patient<RuleDraft>('POST', '/api/v1/rules/draft', { text }),
  addRule: (r: RuleBody) => call<{ rule: Rule; applied: number }>('POST', '/api/v1/rules', r),
  /** All that a rule says, or only whether it is paused. */
  changeRule: (id: string, r: RuleBody | { paused: boolean }) =>
    call<{ rule: Rule; applied: number }>('PATCH', `/api/v1/rules/${encodeURIComponent(id)}`, r),
  /** What a rule would take among the articles of the last days, read or not; nothing is kept. */
  previewRule: (r: RuleBody) => call<RulePreview>('POST', '/api/v1/rules/preview', r),
  /** The same for a rule on what articles are about: the AI reads the newest of those that meet the rest. */
  askRule: (r: RuleBody) => patient<RulePreview>('POST', '/api/v1/rules/preview', { ...r, ask: true }),
  deleteRule: (id: string) => call<void>('DELETE', `/api/v1/rules/${encodeURIComponent(id)}`),
  watchers: () => call<{ watchers: Watcher[] }>('GET', '/api/v1/watchers'),
  addWatcher: (w: WatcherFields) => call<{ watcher: Watcher }>('POST', '/api/v1/watchers', w),
  changeWatcher: (id: string, w: WatcherFields) => call<void>('PATCH', `/api/v1/watchers/${encodeURIComponent(id)}`, w),
  removeWatcher: (id: string) => call<void>('DELETE', `/api/v1/watchers/${encodeURIComponent(id)}`),
  mutes: () => call<{ mutes: Mute[] }>('GET', '/api/v1/mutes'),
  mute: (m: { words: string; for: MuteFor }, lang: string) =>
    call<{ mute: Mute }>('POST', `/api/v1/mutes?lang=${lang}`, m),
  /** The unread articles that would leave the lists; nothing is muted. */
  previewMute: (words: string) => call<{ matches: number; items: Item[] }>('POST', '/api/v1/mutes/preview', { words }),
  /** Ends a mute; back is how many articles are in the lists again. */
  endMute: (id: string) => call<{ back: number }>('DELETE', `/api/v1/mutes/${encodeURIComponent(id)}`),
  hookKey: () => call<{ key: string }>('GET', '/api/v1/watchers/key'),
  renewHookKey: () => call<{ key: string }>('POST', '/api/v1/watchers/key'),
  push: () => call<{ key: string; devices: Device[] }>('GET', '/api/v1/push'),
  allowDevice: (d: { endpoint: string; p256dh: string; auth: string } | { app: true }) =>
    call<{ device: Device }>('PUT', '/api/v1/push/device', d),
  removeDevice: (id: string) => call<void>('DELETE', `/api/v1/push/devices/${encodeURIComponent(id)}`),
  testDevice: () => call<void>('POST', '/api/v1/push/test'),
  seeWatcher: (id: string) => call<void>('POST', `/api/v1/watchers/${encodeURIComponent(id)}/seen`),
  /** What is kept: of a collection, or '-' for what is in none; pages is only what is no article of a source. */
  memory: (p: { q?: string; category?: string; before?: string; pages?: boolean } = {}) => {
    const q = new URLSearchParams()
    if (p.q) q.set('q', p.q)
    if (p.category) q.set('category', p.category)
    if (p.before) q.set('before', p.before)
    if (p.pages) q.set('pages', 'true')
    return call<{ kept: Kept[]; next?: string }>('GET', `/api/v1/memory?${q}`)
  },
  keep: (itemId: number, category = '') => call<{ kept: Kept }>('POST', '/api/v1/memory', { itemId, category }),
  /** Any web page, put in Later by its address: an article of the source of saved pages. */
  saveForLater: (url: string, title = '') => call<{ item: Item }>('POST', '/api/v1/saved', { url, title }),
  /** A book or a document, put in Later as an article, with the file beside it. */
  saveFile: (file: File) =>
    call<{ item: Item }>('POST', `/api/v1/files?name=${encodeURIComponent(file.name)}`, undefined, file),
  /** Any web page, by its address; again for one without its text, tries to read it again. */
  keepPage: (url: string, title = '') => call<{ kept: Kept }>('POST', '/api/v1/memory', { url, title }),
  /** Sends a part of a file to bring in: the first makes it, each other says which it is of and where it goes. */
  importPart: (part: Blob, upload: string, at: number, signal?: AbortSignal) =>
    call<{ upload: string; size: number }>(
      'POST',
      `/api/v1/memory/import/parts${upload && `?upload=${upload}&at=${at}`}`,
      undefined,
      part,
      undefined,
      undefined,
      signal,
    ),
  /** Brings in the links of a file another app gave, or of the two of a Reader library, sent before (memory/sending.ts);
   * with preview, only says what is in them. */
  importSaved: (uploads: string[], preview: boolean) =>
    patient<Imported>('POST', `/api/v1/memory/import${preview ? '/preview' : ''}?uploads=${uploads.join(',')}`),
  importing: () => call<{ waiting: number }>('GET', '/api/v1/memory/import'),
  kept: async (id: number) => {
    const { kept, page } = await call<{ kept: Kept; page?: SharedPage | null }>('GET', `/api/v1/memory/${id}`)
    return { kept: { ...kept, page: page ?? undefined } }
  },
  sharePage: (id: number, renew = false) => call<{ page: SharedPage }>('PUT', `/api/v1/memory/${id}/page`, { renew }),
  unsharePage: (id: number) => call<void>('DELETE', `/api/v1/memory/${id}/page`),
  categories: () => call<{ categories: Category[]; unplaced: number }>('GET', '/api/v1/memory/categories'),
  today: (again = false) =>
    again
      ? patient<Today>('POST', `/api/v1/today/again?lang=${document.documentElement.lang || 'en'}`)
      : call<Today>('GET', `/api/v1/today?lang=${document.documentElement.lang || 'en'}`),
  /** The five fetched ahead, to read them offline: nobody opened Today. */
  todayAhead: () =>
    call<Today>('GET', `/api/v1/today?lang=${document.documentElement.lang || 'en'}`, undefined, undefined, {
      Purpose: 'prefetch',
    }),
  /** Skips what came in while the person was away, but the five. */
  fronts: () => call<{ fronts: Front[] }>('GET', '/api/v1/fronts'),
  front: (id: string) => call<FrontPage>('GET', `/api/v1/fronts/${encodeURIComponent(id)}?lang=${appLanguage()}`),
  moreOfFront: (id: string) =>
    patient<FrontPage>('POST', `/api/v1/fronts/${encodeURIComponent(id)}/more?lang=${appLanguage()}`),
  previewFront: (d: FrontDraws) => call<FrontTrial>('POST', `/api/v1/fronts/preview?lang=${appLanguage()}`, d),
  addFront: (f: FrontDraws & { name: string }) => call<Front>('POST', '/api/v1/fronts', f),
  changeFront: (id: string, f: FrontDraws & { name: string }) =>
    call<Front>('PATCH', `/api/v1/fronts/${encodeURIComponent(id)}`, f),
  removeFront: (id: string) => call<void>('DELETE', `/api/v1/fronts/${encodeURIComponent(id)}`),
  skipRest: () => call<{ changed: number; undo?: string }>('POST', '/api/v1/today/skip-rest'),
  correct: (id: number, more: boolean) =>
    call<Today>('POST', `/api/v1/today/feedback/${id}?lang=${document.documentElement.lang || 'en'}`, { more }),
  uncorrect: (id: number) => call<void>('DELETE', `/api/v1/today/feedback/${id}`),
  pickProposals: () => call<{ proposals: PickProposal[] }>('GET', '/api/v1/today/ideas'),
  answerPickProposal: (key: string, accept: boolean) =>
    call<{ applied: number }>('POST', `/api/v1/today/ideas/${encodeURIComponent(key)}`, { accept }),
  draftPickPrompt: (prompt: string) =>
    patient<{ prompt: string }>('POST', '/api/v1/today/prompt/draft', {
      prompt,
      lang: document.documentElement.lang || 'en',
    }),
  /** What a request would choose today; nothing is saved. Choosing again soon after with the same request takes these. */
  tryPickPrompt: (prompt: string) =>
    patient<TriedPicks>('POST', '/api/v1/today/prompt/try', { prompt, lang: document.documentElement.lang || 'en' }),
  pickPrompt: () => call<{ prompt: string; ai: boolean }>('GET', '/api/v1/today/prompt'),
  setPickPrompt: (prompt: string) => call<{ prompt: string; ai: boolean }>('PUT', '/api/v1/today/prompt', { prompt }),
  changeKept: (id: number, c: { category?: string; note?: string }) => call<void>('PATCH', `/api/v1/memory/${id}`, c),
  /** Orders the memory now: places what has no place, links it, finds what is new about it. */
  orderMemory: () =>
    patient<{ placed: number; categories: Category[]; unplaced: number }>('POST', '/api/v1/memory/order'),
  /** What was started and left before its end, the last one first. */
  /** Something beyond the five: one article out of the ordinary, and a few for each folder. */
  discover,
  refuseSite: (url: string, back = false) => call<void>('POST', '/api/v1/discover/refused', { url, back }),
  engine: () => call<Engine>('GET', '/api/v1/discover/engine'),
  setEngine: (e: EngineInput) => call<Engine>('PUT', '/api/v1/discover/engine', e),
  removeEngine: () => call<void>('DELETE', '/api/v1/discover/engine'),
  tryEngine: (e: EngineInput) => call<{ found: number }>('POST', '/api/v1/discover/engine/try', e),
  explore: () => call<Explore>('GET', '/api/v1/explore'),
  /** The places at hand in the sidebar, in the person's order; not chosen, some stand in. */
  pins: () => call<{ pins: Pin[]; chosen: boolean }>('GET', '/api/v1/pins'),
  setPins: (pins: Pin[]) =>
    call<{ pins: Pin[]; chosen: boolean }>('PUT', '/api/v1/pins', {
      pins: pins.map(({ kind, ref }) => ({ kind, ref })),
    }),
  /** What is lined up to hear, the next one first. Each change answers with the whole of it. */
  queue: () => call<{ items: Item[] }>('GET', '/api/v1/queue'),
  /** At the end, or after another one; 0 is the start. Those there already move. */
  lineUp: (ids: number[], after?: number) => call<{ items: Item[] }>('POST', '/api/v1/queue', { ids, after }),
  leaveQueue: (id: number) => call<{ items: Item[] }>('DELETE', `/api/v1/queue/${id}`),
  fillQueue: (minutes: number) => call<{ items: Item[] }>('POST', '/api/v1/queue/fill', { minutes }),
  clearQueue: () => call<{ items: Item[] }>('PUT', '/api/v1/queue', { ids: [] }),
  halfway: () => call<{ items: Item[] }>('GET', '/api/v1/halfway'),
  /** What fits in some minutes, at the speed one hears at; voice says that this device can read an article out. */
  sitting: (minutes: number, what: 'read' | 'listen' | 'both', speed: number, voice: boolean) =>
    call<Fits>(
      'GET',
      `/api/v1/sitting?${new URLSearchParams({ minutes: `${minutes}`, for: what, speed: `${speed}`, voice: `${voice}` })}`,
    ),
  /** A few highlights to go back to, others every day. */
  givenBack: (limit: number, category = '') =>
    call<{ marks: Mark[] }>(
      'GET',
      `/api/v1/memory/given-back?limit=${limit}${category && `&category=${encodeURIComponent(category)}`}`,
    ),
  /** New articles that follow up something kept, newest first. */
  echoes: () => call<{ echoes: Echo[] }>('GET', '/api/v1/memory/echoes'),
  /** The kept things closest to one, and the new articles that follow it up. */
  askMemory: (subject: string, answer: boolean, lang: string) =>
    patient<Dossier>('POST', '/api/v1/memory/ask', { subject, answer, lang }),
  known: (itemId: number) => call<{ known: Kept[] }>('GET', `/api/v1/items/${itemId}/known`),
  related: (id: number) => call<{ related: Kept[]; echoes: Echo[] }>('GET', `/api/v1/memory/${id}/related`),
  how: () => call<How>('GET', '/api/v1/today/how'),
  weigh: (signals: Partial<Record<Signal['kind'], number>>) => call<How>('PUT', '/api/v1/today/signals', signals),
  tables: () => call<{ tables: TableSeen[] }>('GET', '/api/v1/tables'),
  addTable: (name: string, lay: ToLay = {}) => call<Table>('POST', '/api/v1/tables', { name, ...lay }),
  table: (id: string) => call<Table>('GET', tableAt(id)),
  /** Leaving, it is sent also while the page goes away. */
  changeTable: (id: string, change: TableChange, leaving = false) =>
    call<Pick<Table, 'pageN' | 'changed' | 'groups'>>('PATCH', tableAt(id), change, undefined, undefined, leaving),
  removeTable: (id: string) => call<void>('DELETE', tableAt(id)),
  layOnTable: (id: string, lay: ToLay) =>
    call<{ cards: TableCard[]; there: number; groups: string[][] }>('POST', `${tableAt(id)}/cards`, lay),
  arrangeTable: (id: string, how: { by: 'meaning' | 'links'; cards?: string[]; heights?: Record<string, number> }) =>
    call<{ cards: Placed[]; was: Placed[]; groups: string[][] }>('POST', `${tableAt(id)}/arrange`, how),
  tableOffers: (id: string, q: string) =>
    call<{ cards: TableCard[]; near: number }>('GET', `${tableAt(id)}/offers?q=${encodeURIComponent(q)}`),
  /** The text with its numbered sources, as Markdown. */
  tableText: async (id: string, lang: string) => {
    const r = await fetch(tableTextAt(id, lang)).catch(() => undefined)
    if (!r?.ok) throw new Refusal(r?.status ?? 0, 'offline', '')
    return r.text()
  },
  draftTable: (id: string) => call<{ page: TableBlock[] }>('GET', `${tableAt(id)}/draft`),
  atlas: (p: { q?: string; kind?: EntityKind } = {}) => {
    const q = new URLSearchParams()
    if (p.q) q.set('q', p.q)
    if (p.kind) q.set('kind', p.kind)
    return call<Atlas>('GET', `/api/v1/atlas${q.size ? `?${q}` : ''}`)
  },
  name: (id: number) => call<{ name: NameOf }>('GET', `/api/v1/atlas/${id}`),
  /** What the person says of a name: what it is, that it is none, or which other it is (0 takes that back). */
  changeName: (id: number, what: { kind?: EntityKind; hidden?: boolean; sameAs?: number }) =>
    call<void>('PATCH', `/api/v1/atlas/${id}`, what),
  galaxy: () => call<Galaxy>('GET', '/api/v1/galaxy'),
  /** The stars a search is about, best first: an article's id, or minus that of a kept thing. */
  /** What a list says of some of its articles: 60 at most. */
  worlds: (lang: string) => call<Worlds>('GET', `/api/v1/galaxy/sources?lang=${encodeURIComponent(lang)}`),
  galaxyArticles: (ids: number[]) => call<{ items: Item[] }>('GET', `/api/v1/galaxy/articles?ids=${ids.join(',')}`),
  /** The articles close to a collection that are not in it, those with the most ties to it first. */
  closeTo: (collection: string) =>
    call<{ articles: GalaxyStar[] }>('GET', `/api/v1/galaxy/close?collection=${encodeURIComponent(collection)}`),
  searchGalaxy: (q: string) => call<{ stars: number[] }>('GET', `/api/v1/galaxy/search?q=${encodeURIComponent(q)}`),
  markItems: (ids: number[], read: boolean) => call<{ marked: number }>('POST', '/api/v1/items/read', { ids, read }),
  stats: (period: StatsPeriod) =>
    call<Stats>('GET', `/api/v1/stats?period=${period}&timezone=${encodeURIComponent(timezone())}`),
  setPrices: (prices: Record<string, Price>) =>
    call<{ prices: Record<string, Price> }>('PUT', '/api/v1/stats/prices', { prices }),
  forget: (id: number) => call<void>('DELETE', `/api/v1/memory/${id}`),
  mark: (id: number, m: { quote: string; at: number; note?: string }) =>
    call<{ mark: Mark }>('POST', `/api/v1/memory/${id}/marks`, m),
  changeMark: (id: number, change: { note?: string; question?: string; hide?: number[]; again?: Again }) =>
    call<void>('PATCH', `/api/v1/marks/${id}`, change),
  removeMark: (id: number) => call<void>('DELETE', `/api/v1/marks/${id}`),
  suggestions: () => call<{ suggestions: Suggestion[] }>('GET', '/api/v1/suggestions'),
  dismiss: (key: string) => call<void>('POST', '/api/v1/suggestions/dismiss', { key }),
  ai: () => call<AIConfig>('GET', '/api/v1/ai'),
  setAI: (c: AIInput) => call<AIConfig>('PUT', '/api/v1/ai', c),
  /** Tries the configuration on screen without saving it; a key or a wait (minutes) left out is the saved one. */
  tryAI: (c: AIInput, wait?: number) =>
    patient<{ chat: Tried; embed?: Tried }>('POST', '/api/v1/ai/try', { ...c, wait }),
  search: () => call<SearchModel>('GET', '/api/v1/search'),
  sound: () => call<SoundServices>('GET', '/api/v1/sound'),
  setSound: (c: SoundInput) => call<SoundServices>('PUT', '/api/v1/sound', c),
  trySound: (c: SoundInput) => call<Tried>('POST', '/api/v1/sound/try', c),
  /** How the writing of what is said in an episode goes; starting it, or going on; stopping it. */
  transcript: (id: number) => call<SoundWork>('GET', `/api/v1/items/${id}/transcript`),
  writeTranscript: (id: number) => call<SoundWork>('POST', `/api/v1/items/${id}/transcript`),
  stopTranscript: (id: number) => call<void>('DELETE', `/api/v1/items/${id}/transcript`),
  /** The same for the sound of an article; removing one stops its making first. */
  speech: (id: number) => call<SoundWork>('GET', `/api/v1/items/${id}/sound`),
  makeSpeech: (id: number) => call<SoundWork>('POST', `/api/v1/items/${id}/sound`),
  removeSpeech: (id: number) => call<void>('DELETE', `/api/v1/items/${id}/sound`),
  setSearch: (c: SearchInput) => call<SearchModel>('PUT', '/api/v1/search', c),
  /** Makes one vector with the choice on screen, saved or not. */
  trySearch: (c: SearchInput) => call<Tried>('POST', '/api/v1/search/try', c),
  edition: () => call<Edition>('GET', '/api/v1/edition'),
  finishEdition: (ids: number[]) => call<void>('POST', '/api/v1/edition/done', { ids }),
  changes: (id: number, from?: number) =>
    call<Changes>('GET', `/api/v1/items/${id}/changes${from ? `?from=${from}` : ''}`),
  similar: (id: number) => call<{ items: Item[] }>('GET', `/api/v1/items/${id}/similar`),
  deleteAI: () => call<void>('DELETE', '/api/v1/ai'),
  testAI: () => patient<{ answer: string; model: string }>('POST', '/api/v1/ai/test'),
  ask: (question: string, lang: string) =>
    patient<{ answer: string; sources: Cited[] }>('POST', '/api/v1/ask', { question, lang }),
  /** Words of an article or of something kept, explained, translated or asked about by the person's AI, which answers in
   * lang and translates into the language chosen for that. */
  passage: (of: { item: number } | { kept: number }, ask: PassageAsk, lang: string) =>
    patient<{ text: string }>('POST', '/api/v1/passage', {
      ...of,
      ...ask,
      lang: ask.do === 'translate' ? translateInto(lang) : lang,
    }),
  /** Goes on translating an article: again until translated is total. */
  translation: (id: number, lang: string) =>
    patient<{ translation: Translation }>('POST', `/api/v1/items/${id}/translation`, { lang }),
  /** In the language of the app, unless the instructions name another; with a language, in that one whatever they say.
   * Refresh makes it again. */
  summary: (id: number, lang: string, language?: string, refresh?: boolean) =>
    patient<{ summary: string }>('POST', `/api/v1/items/${id}/summary`, {
      lang,
      language,
      refresh: refresh || undefined,
    }),
  summaryPrompt: () => call<SummaryPrompt>('GET', '/api/v1/summary/prompt'),
  /** How many minutes Read waits for the AI, and the choices. */
  aiWait: () => call<AIWait>('GET', '/api/v1/ai/wait'),
  setAIWait: (minutes: number) => call<AIWait>('PUT', '/api/v1/ai/wait', { minutes }),
  /** Empty goes back to Read's own instructions. */
  setSummaryPrompt: (prompt: string) => call<SummaryPrompt>('PUT', '/api/v1/summary/prompt', { prompt }),
  tokens: () => call<{ tokens: Token[] }>('GET', '/api/v1/tokens'),
  addToken: (name: string, app = false) =>
    call<{ token: Token; secret: string }>('POST', '/api/v1/tokens', app ? { name, app } : { name }),
  deleteToken: (id: string) => call<void>('DELETE', `/api/v1/tokens/${encodeURIComponent(id)}`),
  importOPML: (xml: string) => call<{ added: number; skipped: number }>('POST', '/api/v1/opml', undefined, xml),
}
