import {
  useCallback,
  useEffect,
  useMemo,
  useLayoutEffect,
  useRef,
  useState,
  type ComponentProps,
  type FormEvent,
  type PointerEvent,
  type ReactNode,
  type RefObject,
} from 'react'
import { LanguageSelect } from './LanguageSelect'
import { rightToLeft, translationChoices, type TranslationChoice } from './languages'
import type { Run } from '../time/sitting'
import { Ribbon } from '../time/Ribbon'
import { useQueueActions } from '../player/useQueueActions'
import type { Entity, Item, Kept, Mark, OTDItem, Translation } from '../api'
import { useCollectionHue } from '../collections/hues'
import type { Words } from '../i18n/words'
import { useKeyOf, useKeys } from '../keys/useKeys'
import { usePlayer, useShown } from '../player/usePlayer'
import { Button, Chip, Icon, Problem, SegmentedControl, type IconName } from '../ui'
import { Edits } from './Edits'
import { Episode } from './Episode'
import { imagesWait } from '../offline/copy'
import { holdSound } from '../offline/sounds'
import type { AskAbout } from '../memory/AskPassage'
import { sameName } from './collections'
import { EpisodeText } from './EpisodeText'
import { isEpisode, minutesOf } from './episodes'
import { Dialog } from './Dialog'
import { KeptMenu } from './KeptMenu'
import { Cover, Glow } from '../podcasts/Cover'
import { Piece } from './Piece'
import { levels } from './collections'
import { untitled } from './untitled'
import { Similar } from './Similar'
import { Summary, type SummaryWriting } from './Summary'
import { Pages, type Turned } from './Pages'
import { useTextLook } from './textLook'
import { TextLookMenu } from './TextLookMenu'
import { useChapters } from './contents'
import { Outline, useMargin } from './Outline'
import { PullOn } from './PullOn'
import { ContentsMenu } from './ContentsMenu'
import { putOff, shortDay } from './place'
import { whereIs } from '../library/when'
import { actsOn, EntryBar } from './EntryBar'
import { useLayOn } from '../tables/laying'
import type { Decide } from './ItemRow'
import { stateOf } from './state'
import { fileOf, hasPages, originalOf, pageTurn } from './original'
import { PdfPages } from './PdfPages'
import { Video } from './Video'
import { WayBack } from '../memory/Prose'
import { directionOf } from '../rich/dress'
import { goToPlace, isTimed, placeIn, secondIn, usePlace } from './usePlace'
import { useWatch } from './useWatch'
import { WholeText, type PageWork } from './WholeText'
import { MakeSpeech, WriteSaid } from './SoundWork'

/** How many of its names an article shows at its end, before one asks for the others. */
const NAMES = 8

/** How long an article is open before the next is read ahead: who only looks in does not ask for more. */
const AHEAD = 4000

/** One article on a quiet page: a few icon actions, the title large, then the text in a serif. Similar articles and
 * the summary come from the container, which fetches them. */
/** That its site says it is behind a paywall, with the padlock that says it in the lists. */
const Paid = ({ words }: { words: Words }) => (
  <>
    {' · '}
    <span className="whitespace-nowrap">
      <Icon name="lock" size="xs" className="me-1 inline-block align-[-0.1em]" />
      {words.paid}
    </span>
  </>
)

export function ArticleView({
  words,
  item,
  lang,
  labels,
  ai,
  summary,
  summing,
  summaryWriting,
  failed,
  page,
  onPage,
  onFeed,
  onWritten,
  similar,
  onSummarise,
  translation,
  onTranslate,
  into = 'interface',
  onInto,
  onAsk,
  onAbout,
  onOpen,
  onGalaxy,
  onBack,
  onPatch,
  onCorrect,
  onLabel,
  onRemoveAILabels,
  decide,
  marks,
  onKeep,
  inMemory,
  onMark,
  onMarkNote,
  onUnmark,
  otd,
  onOpenTodo,
  known = [],
  seen,
  onOpenKept,
  columns,
  whole = false,
  readAtEnd = true,
  next: nextOne,
  advance = true,
  steps,
  inTime,
  onPieceRead,
  onPieceDone,
  onNextNear,
  onTextWidth,
  onSource,
}: {
  words: Words
  item: Item
  lang: string
  labels: string[]
  ai: boolean
  summary?: string
  summing?: boolean
  /** Its language, and writing it again. Absent on the demo, whose AI pretends. */
  summaryWriting?: SummaryWriting
  failed?: string
  /** What is happening with the article's page, reading the whole text from it, and going back to the feed's. */
  page?: PageWork
  onPage?: () => void
  onFeed?: () => void
  /** What is said in the episode was written, or the sound of the article made: it is to be read again. Absent on the
   * demo. */
  onWritten?: () => void
  similar: Item[]
  onSummarise: () => void
  /** The article in another language, null while its first words are awaited; and showing it, or the original again. */
  translation?: Translation | null
  onTranslate?: () => void
  /** What it is translated into, and another. */
  into?: TranslationChoice
  onInto?: (choice: TranslationChoice) => void
  /** Asks the AI about words selected in the text. */
  onAsk?: AskAbout
  onAbout: (e: Entity) => void
  onOpen: (it: Item) => void
  /** Goes to it on the map of the galaxy. */
  onGalaxy?: () => void
  onBack: () => void
  onPatch: (id: number, s: Pick<Item, 'read'>) => void
  /** The person's thumb: more like this, or less; the same one again takes it back. */
  onCorrect?: (more: boolean) => void
  onLabel: (id: number, label: string, on: boolean) => void
  /** Takes the article out of every collection the AI put it in. */
  onRemoveAILabels: (id: number) => void
  /** What can be decided about it, and about those offered after it. */
  decide?: (item: Item) => Decide
  /** The person's highlights, when the article is kept. */
  marks?: Mark[]
  onKeep: () => void
  /** Once kept: whether this is the demo, and what follows when it leaves the memory or a change is not saved. */
  inMemory?: Pick<ComponentProps<typeof KeptMenu>, 'demo' | 'onForgotten' | 'onPlaced' | 'onProblem'>
  /** Highlights words, keeping the article first if needed. */
  onMark: (quote: string, at: number, note: string) => void
  onMarkNote: (id: number, note: string) => void
  onUnmark: (id: number) => void
  /** Whether the article is in the person's OpenTodo, when they linked one. */
  otd?: OTDItem
  /** Sends the article to OpenTodo now. */
  onOpenTodo?: () => void
  /** What the person already kept close to this article, each with its highlights. */
  known?: Kept[]
  onOpenKept?: (id: number) => void
  /** When the person was last at the article, before opening it now. */
  seen?: string
  /** On a computer: whether the article is alone, without the list beside it, and changing it. */
  columns?: { one: boolean; onToggle: () => void }
  /** Nothing is beside the article: the way back shows on a computer too. */
  whole?: boolean
  /** Whether its end makes it read; else only the person does. */
  readAtEnd?: boolean
  /** The next article to read, offered once at the end. */
  next?: Item
  /** Whether what is decided here opens the next one. */
  advance?: boolean
  /** The articles around it in the list it was opened from, and how many are left to read there. Absent when it is in none. */
  steps?: { left: number; next?: () => void; previous?: () => void }
  /** It is what one is at in the time they have: then that says what comes after. */
  inTime?: Run
  /** The person is at this point of it, from 0 to 1. */
  onPieceRead?: (at: number) => void
  /** Goes on to what comes after it there, or to the end; done says that this was read to its end. */
  onPieceDone?: (done: boolean) => void
  /** It is about to be asked for. */
  onNextNear?: (it: Item) => void
  /** The person chose how wide the text is: its column makes room for it. */
  onTextWidth?: () => void
  /** Of an episode: opens the page of its podcast. */
  onSource?: () => void
}) {
  const collectionHue = useCollectionHue()
  const [label, setLabel] = useState('')
  /** The article whose names are all shown, and not only the first. */
  const [everyName, setEveryName] = useState<number>()
  const columnsKey = useKeyOf('columns')
  const wholeKey = useKeyOf('whole')
  const turnPage = pageTurn(item, page, { onPage, onFeed })
  const { press, watching, watch, heard } = useWatch(item.id)
  const soFar = useReadSoFar(item.id)
  const [turned, setTurned] = useState<Turned & { id: number }>({ id: item.id, read: 0, on: false })
  const onTurn = useCallback((t: Turned) => setTurned({ id: item.id, ...t }), [item.id])
  const player = usePlayer()
  const { now, plays } = useShown(player)
  const mine = now?.item.id === item.id
  const playing = mine && (now.state === 'playing' || now.state === 'loading')
  const timed = plays.episodes && isTimed(item)
  const at = mine ? now.at : (item.position ?? 0)
  /** The pages of a PDF in place of its text, as the person chose for this article; the page, and the place in the text,
   * to go back to. */
  const [chosen, setChosen] = useState<{ id: number; pages: boolean; page: number; place: number }>()
  const look = chosen?.id === item.id ? chosen : { id: item.id, pages: false, page: 1, place: 0 }
  /** Only pictures of pages: there is no text to choose. */
  const blank = hasPages(item) && !item.content && !item.summary
  const pages = blank || look.pages
  /** The text itself a page at a time, for what is only read: not for what is heard or watched. */
  const canPage = !pages && !isEpisode(item) && !item.video
  const textLook = useTextLook()
  const paged = textLook.flow === 'pages' && canPage
  // Those of another article say nothing of this one.
  const { read, on } = [paged ? turned : soFar].find((at) => at.id === item.id) ?? { read: 0, on: false }
  const piece = inTime?.pieces[inTime.at]
  const after = inTime?.pieces[inTime.at + 1]
  const partRead = !!piece?.of && inTime!.done[inTime!.at] >= 1
  const next = inTime ? after?.item : nextOne
  const pieceRead = useRef(onPieceRead)
  useEffect(() => {
    pieceRead.current = onPieceRead
  })
  useEffect(() => pieceRead.current?.(read / 100), [item.id, read])
  // Opening an article does not mark it read: its end does. An episode is read once it is heard, where it can be.
  const onEnd =
    !readAtEnd || item.read || (isEpisode(item) && plays.episodes) ? undefined : () => onPatch(item.id, { read: true })
  const text = usePlace(
    item,
    // A translation has places of its own, and the pages are not the text.
    (playing && (timed || !isEpisode(item))) || !!translation || pages,
    player && timed ? { at, onRead: (second, over) => player.readTo(item, second, over) } : undefined,
    onEnd,
    // What was put off waits for the person to say it, and the rest of a text may still be coming from its page.
    !putOff(item) && item.page !== 'wanted' && !item.video,
    paged,
  )
  const html = translation?.content ?? item.content ?? `<p>${item.summary}</p>`
  const bare = useMemo(() => untitled(translation?.title ?? item.title, html), [translation, item.title, html])
  const chapters = useChapters(text, html, isEpisode(item) || item.video ? 0 : item.minutes, item.chapters)
  const contents = !pages && chapters.length > 0
  const margin = useMargin(text, whole && contents && !paged)
  /** Where one was before a chapter took them elsewhere. */
  const [from, setFrom] = useState<{ id: number; place: number }>()
  const leaving = () => {
    const place = text.current ? placeIn(text.current) : 0
    setFrom(place > 0 ? { id: item.id, place } : undefined)
  }
  // At its very end the key that reads on goes to the next article, which is there already.
  const goOn = inTime ? () => (onEnd?.(), onPieceDone?.(true)) : next && (() => onOpen(next))
  useKeys('article', goOn && !paged ? { pageNext: (e) => (e.repeat || !atEnd(text.current) ? false : goOn()) } : {})
  const near = useRef(onNextNear)
  useEffect(() => {
    near.current = onNextNear
  })
  const nextID = next?.id
  useEffect(() => {
    if (!next || !near.current || after?.as === 'listen') return
    const t = setTimeout(() => near.current?.(next), AHEAD)
    return () => clearTimeout(t)
    // oxlint-disable-next-line react/exhaustive-deps
  }, [item.id, nextID])
  const showPages = (on: boolean) => setChosen({ ...look, pages: on, place: on ? placeIn(text.current!) : look.place })
  // Back to the text where it was left.
  useLayoutEffect(() => {
    if (chosen && !chosen.pages && chosen.place > 0 && text.current) goToPlace(text.current, chosen.place)
    // oxlint-disable-next-line react/exhaustive-deps
  }, [chosen?.pages])
  /** From the paragraph at the top of the page. */
  const hear = () =>
    timed
      ? player?.play(item, secondIn(text.current!, at))
      : player?.say(item, pages ? look.place : placeIn(text.current!))
  const listen =
    player &&
    item.content &&
    !item.video &&
    !translation &&
    (isEpisode(item) ? timed : plays.articles || (item.spoken && plays.episodes))
      ? { label: playing ? words.pause : words.listen, on: mine }
      : undefined
  const pressListen = () => (playing ? player?.pause() : mine ? player?.play(item) : hear())
  // The whole text may come while the feed's is being said.
  useEffect(() => player?.text(item), [player, item])
  // Its sound is at hand before the press that plays it, and stays on the device to be heard without a network.
  useEffect(() => void holdSound(item, !imagesWait()).catch(() => {}), [item])
  const [how, setHow] = useState(false)
  const [more, setMore] = useState(false)
  /** The menu of what the memory holds of an article. */
  const [keptMenu, setKeptMenu] = useState<{ id: number; wide: boolean }>()
  const keptOpen = keptMenu?.id === item.id && item.kept ? keptMenu : undefined
  // Keeping never leaves the article: pressed again, it says where it is kept.
  function pressKeep() {
    if (!item.kept || !inMemory) onKeep()
    else if (keptOpen) closeKept()
    else setKeptMenu({ id: item.id, wide: window.matchMedia?.('(min-width: 1024px)').matches ?? true })
  }
  function closeKept() {
    setKeptMenu(undefined)
  }
  const keptMenuOf = (wide: boolean) =>
    inMemory && (
      <KeptMenu
        {...inMemory}
        key={item.kept}
        words={words}
        keptId={item.kept!}
        wide={wide}
        onForgotten={() => {
          closeKept()
          inMemory.onForgotten()
        }}
        onClose={closeKept}
      />
    )
  /** What is decided here: done with the article, one goes on to the next. With none left, or for who wants it so, back
   * to where it was opened, unless its list is beside it. */
  const mineTo = ((): Decide | undefined => {
    const own = decide?.(item)
    if (!own) return
    const back =
      (run: (it: Item) => void, leaves: boolean, done = false) =>
      () => {
        run(item)
        if (!leaves) return
        if (inTime) onPieceDone?.(done)
        else if (advance && nextOne) onOpen(nextOne)
        else if (whole || !(window.matchMedia?.('(min-width: 1024px)').matches ?? true)) onBack()
      }
    return {
      ...own,
      onRead: back(own.onRead, stateOf(item) !== 'read', true),
      onLater: (_: Item, until: string) => back((it) => own.onLater(it, until), !!until)(),
      onSkip: back(own.onSkip, stateOf(item) !== 'skipped'),
      onKeep: pressKeep,
    }
  })()
  useEffect(() => {
    if (!how) return
    const t = setTimeout(() => setHow(false), 3500)
    return () => clearTimeout(t)
  }, [how])
  const sheet = useRef<HTMLDivElement>(null)
  const swipes = useSwipes(sheet, item.id, { onBack, steps: paged || pages ? undefined : steps })
  function addLabel(e: FormEvent) {
    e.preventDefault()
    const l = sameName([...item.labels, ...labels], label)
    if (l && !item.labels.includes(l)) onLabel(item.id, l, true)
    setLabel('')
  }
  const episode = isEpisode(item)
  /** The language of the text, for what reads it aloud and for its direction. */
  const spoken: { lang?: string; dir?: 'rtl' } =
    translation && into !== 'interface'
      ? { lang: into, dir: rightToLeft(into) ? 'rtl' : undefined }
      : { dir: directionOf(translation?.title ?? item.title) }
  const cover = { name: item.source, picture: item.picture }
  const minutes = minutesOf(item)
  // What is left of an episode is in its player.
  const length = minutesOf({ ...item, position: undefined })
  const date = shortDay(new Date(item.published), lang)
  /** The room under the text for what lies at the foot of a phone. */
  const foot = `pb-16 ${similar.length > 0 ? '' : 'max-lg:pb-[calc(8rem+var(--player-room,0px)+env(safe-area-inset-bottom))]'}`
  const body = (
    <>
      {translation !== undefined && onTranslate && (
        <Translated words={words} at={translation} into={into} onInto={onInto} onOriginal={onTranslate} />
      )}
      {otd?.sent && otd.task && (
        <a
          href={otd.task}
          target="_blank"
          rel="noopener noreferrer"
          className="mt-4 inline-flex items-center gap-2 rounded-full bg-accent-soft px-3 py-1 text-meta text-accent"
        >
          <Icon name={otd.closed ? 'check' : 'list-checks'} size="xs" />
          {otd.closed ? words.otdDone : otd.digest ? words.otdInDigest : words.otdIn(otd.project ?? '')}
          <Icon name="external-link" size="xs" />
        </a>
      )}
      <Problem>{failed}</Problem>
      <Edits key={`edits ${item.id}`} words={words} item={item} lang={lang} seen={seen} />
      {known.length > 0 && <Known words={words} known={known} onOpen={onOpenKept} />}
      {summary !== undefined && (
        <Summary key={item.id} words={words} source={summary} item={item} writing={summaryWriting} />
      )}
      {!episode && <Episode words={words} item={item} />}
      {item.video && (
        <Video key={press} words={words} item={item} from={watching?.from} onPlay={watch} onTime={heard} />
      )}
      {pages && (
        <div className="mt-5">
          <PdfPages
            key={item.id}
            words={words}
            url={fileOf(item.id)}
            page={look.page}
            away={on}
            onPage={(page) => page !== look.page && setChosen({ ...look, page })}
            onEnd={() => onEnd?.()}
          />
        </div>
      )}
      <div ref={text} {...spoken} hidden={pages} className="mt-10">
        <EpisodeText
          item={item}
          onSecond={item.video ? watch : undefined}
          video={watching}
          words={words}
          html={html}
          marks={translation ? undefined : marks}
          cite={[item.title, item.file ? item.author : item.source, item.url].filter(Boolean).join(', ')}
          from={{ title: item.title, source: item.file ? item.author : item.source }}
          address={item.url}
          names={translation || !textLook.names ? undefined : item.entities}
          onName={onAbout}
          onMark={translation ? undefined : onMark}
          onAsk={ai ? onAsk : undefined}
          onNote={onMarkNote}
          onUnmark={onUnmark}
        />
      </div>
      <WholeText words={words} item={item} work={page} onPage={translation ? undefined : onPage} onFeed={onFeed} />
      {onWritten && isEpisode(item) && !item.transcript && item.page !== 'said' && (
        <WriteSaid key={item.id} words={words} item={item} onWritten={onWritten} />
      )}
      {onWritten && !isEpisode(item) && !item.video && item.content && (
        <MakeSpeech
          key={`${item.id} ${!!item.spoken}`}
          words={words}
          item={item}
          playing={playing}
          onListen={() => (playing ? player?.pause() : mine ? player?.play(item) : player?.say(item, 0))}
          onChange={onWritten}
          onRemove={() => mine && player?.close()}
        />
      )}
      {/* What it is about and its collections are for who has read it. */}
      <div className="-ms-1 mt-10 flex flex-wrap items-center gap-x-1.5 gap-y-1 text-meta text-muted">
        {item.entities && item.entities.length > 0 && (
          <ul aria-label={words.about} className="contents">
            {(everyName === item.id ? item.entities : item.entities.slice(0, NAMES)).map((e) => (
              <li key={e.id}>
                <button
                  type="button"
                  data-tip={e.kind ? words[e.kind] : undefined}
                  onClick={() => onAbout(e)}
                  className="cursor-pointer rounded-chip px-1 hover:bg-hover hover:text-strong"
                >
                  {e.kind === 'topic' ? `#${e.name}` : e.name}
                </button>
              </li>
            ))}
            {item.entities.length > NAMES && everyName !== item.id && (
              <li>
                <button
                  type="button"
                  onClick={() => setEveryName(item.id)}
                  className="cursor-pointer rounded-chip px-1 text-muted underline decoration-dotted underline-offset-4 hover:bg-hover hover:text-strong"
                >
                  {words.atlas.more(item.entities.length - NAMES)}
                </button>
              </li>
            )}
          </ul>
        )}
        <form className="contents" onSubmit={addLabel}>
          {item.labels.length > 0 && <span className="basis-full" />}
          {item.labels.map((l) => {
            const ai = item.aiLabels?.find((a) => a.label === l)
            const by = ai && (ai.temporary ? words.temporaryLabel : words.labelByAI)
            return (
              <button
                key={l}
                type="button"
                aria-label={by ? `${words.removeLabel(l)} (${by})` : words.removeLabel(l)}
                onClick={() => onLabel(item.id, l, false)}
                className="inline-flex cursor-pointer items-center max-lg:py-1.5 pointer-coarse:min-h-11"
              >
                <Chip hue={collectionHue(l)} temporary={ai?.temporary} title={by}>
                  {ai && <Icon name="sparkles" size="xs" />}
                  {levels(l)} <span aria-hidden>×</span>
                </Chip>
              </button>
            )
          })}
          <span className="flex min-w-48 flex-1 items-center gap-1 max-lg:basis-full">
            <input
              value={label}
              onChange={(e) => setLabel(e.target.value)}
              placeholder={`+ ${words.addLabel}`}
              aria-label={words.newLabel}
              list="labels"
              maxLength={200}
              className="w-full max-w-72 rounded-control bg-transparent px-1 py-1.5 text-meta text-default outline-none pointer-coarse:min-h-11 max-lg:max-w-none placeholder:text-faint focus:bg-sunken"
            />
            {label.trim() && (
              <Button type="submit" size="sm" className="pointer-coarse:min-h-11">
                {words.add}
              </Button>
            )}
          </span>
          <datalist id="labels">
            {labels.map((l) => (
              <option key={l} value={l} />
            ))}
          </datalist>
          {!!item.aiLabels?.length && (
            <button
              type="button"
              onClick={() => onRemoveAILabels(item.id)}
              className="cursor-pointer rounded-chip px-1 text-meta text-muted max-lg:py-1.5 hover:bg-hover hover:text-strong"
            >
              {words.removeAILabels}
            </button>
          )}
        </form>
      </div>
      {next && (
        <section aria-labelledby="then" className="mt-12 border-t border-soft pt-8">
          <h2 id="then" className="text-meta text-muted">
            {inTime ? words.time.then : words.thenIfYouLike}
          </h2>
          <ul className="mt-5">
            <Piece
              item={next}
              words={words}
              lang={lang}
              decide={inTime ? undefined : decide?.(next)}
              onOpen={goOn ?? onOpen}
            />
          </ul>
          {inTime && (
            <Button variant="primary" className="mt-6 rounded-full px-6 max-lg:min-h-11" onClick={goOn}>
              {words.goOn}
            </Button>
          )}
        </section>
      )}
      {inTime && !next && (
        <section className="mt-12 flex justify-center border-t border-soft pt-8">
          <Button className="rounded-full px-6 max-lg:min-h-11" onClick={goOn}>
            {words.time.finish}
          </Button>
        </section>
      )}
    </>
  )
  const article = (
    <>
      <p className={`flex items-center gap-1.5 text-meta text-muted ${spoken.dir === 'rtl' ? 'justify-end' : ''}`}>
        {!item.url && (
          <Icon
            name={item.file ? 'file-text' : 'mail'}
            size="xs"
            label={item.file ? words.document : words.newsletter}
          />
        )}
        <span>
          <bdi>{item.source}</bdi> · <time dateTime={item.published}>{date}</time>
          {item.author && (
            <>
              {' '}
              · <bdi>{item.author}</bdi>
            </>
          )}
          {minutes ? ` · ${words.minutes(minutes)}` : ''}
          {item.paid && <Paid words={words} />}
          {item.read ? ` · ${whereIs(item, words, lang)}` : ''}
        </span>
      </p>
      <h1 {...spoken} className={bare ? 'sr-only' : 'article-title mt-4 text-strong'}>
        {translation?.title ?? item.title}
      </h1>
      {body}
    </>
  )
  const others = similar.length > 0 && (
    <Similar
      words={words}
      lang={lang}
      items={similar}
      decide={decide}
      onOpen={onOpen}
      onGalaxy={onGalaxy}
      inset={paged}
    />
  )
  return (
    <div
      {...swipes}
      className={`relative flex touch-pan-y touch-pinch-zoom flex-col ${paged ? 'h-[calc(100dvh-var(--player-room,0px))] overflow-hidden lg:h-full' : 'min-h-full max-lg:min-h-dvh'}`}
    >
      {episode && <Glow of={cover} />}
      {/* Pages say their number at the foot. */}
      {!paged && inTime && (
        <Ribbon
          pieces={inTime.pieces}
          done={inTime.done}
          label={words.readSoFar(read)}
          className="pointer-events-none sticky top-0 z-20 -mb-1 h-1 gap-0.5"
        />
      )}
      {!paged && !inTime && (
        <div
          role="progressbar"
          aria-label={words.readSoFar(read)}
          aria-valuenow={read}
          aria-valuemin={0}
          aria-valuemax={100}
          className="pointer-events-none sticky top-0 z-20 h-0.5"
        >
          <div
            className="h-full bg-accent transition-[width] duration-(--duration-ui) ease-calm motion-reduce:transition-none"
            style={{ width: `${read}%` }}
          />
        </div>
      )}
      {/* The few tools of reading leave while one reads on (in pages only on a phone, as their room is there anyway), and are back with the first move up, or the keys on them. */}
      <div
        className={`sticky top-0 z-10 flex h-12 items-center gap-1 px-3 transition-[translate,opacity] duration-(--duration-emphasis) ease-calm focus-within:translate-y-0 focus-within:opacity-100 max-lg:box-content max-lg:pt-[env(safe-area-inset-top)] motion-reduce:transition-none ${episode && read === 0 ? '' : 'bg-surface/95 backdrop-blur'} ${on ? `-translate-y-full opacity-0 ${paged ? 'lg:translate-y-0 lg:opacity-100' : ''}` : ''}`}
      >
        <Tool label={words.back} className={whole ? '' : 'lg:hidden'} onClick={onBack}>
          <Icon name="arrow-left" />
        </Tool>
        {columns && (
          <Tool
            label={columns.one ? words.showList : words.hideList}
            shortcut={columnsKey}
            className="max-lg:hidden"
            onClick={columns.onToggle}
          >
            <Icon name={columns.one ? 'panel-left-open' : 'panel-left-close'} />
          </Tool>
        )}
        {steps && <Steps words={words} steps={steps} />}
        {mineTo && (
          <EntryBar
            item={item}
            words={words}
            lang={lang}
            decide={mineTo}
            kept={keptOpen?.wide && keptMenuOf(true)}
            named
            className="max-lg:hidden"
          />
        )}
        {hasPages(item) && !blank && (
          <SegmentedControl
            label={words.fileView}
            options={[
              { id: 'text', label: words.fileText },
              { id: 'pages', label: words.filePages },
            ]}
            value={pages ? 'pages' : 'text'}
            onChange={(v) => showPages(v === 'pages')}
            className="max-lg:[&>button]:min-h-11"
          />
        )}
        <div className="ml-auto flex items-center gap-1">
          {/* Of a part, once it was read, this is the way on; before, the way back to all of it. */}
          {inTime && piece && (
            <Button
              variant="ghost"
              size="sm"
              className={`rounded-full tabular-nums ${partRead ? 'bg-accent-soft text-accent' : 'text-muted'}`}
              onClick={() => (partRead ? onPieceDone?.(true) : onBack())}
            >
              {partRead
                ? after
                  ? words.time.onTo
                  : words.time.finish
                : words.time.piece(inTime.at + 1, inTime.pieces.length)}
            </Button>
          )}
          {/* The tools are five at most: with the contents, listening is in the sheet. */}
          {contents && !margin ? (
            <ContentsMenu key={item.id} words={words} chapters={chapters} text={text} onPick={leaving} />
          ) : (
            listen && (
              <Tool label={listen.label} pressed={listen.on} onClick={pressListen}>
                <Icon name="headphones" />
              </Tool>
            )
          )}
          {turnPage && !pages && (
            <Tool
              label={item.page === 'read' ? words.pageBack : words.pageTake}
              shortcut={wholeKey}
              pressed={item.page === 'read'}
              className="max-lg:hidden"
              onClick={turnPage}
            >
              <Icon name="file-text" />
            </Tool>
          )}
          {!pages && <TextLookMenu words={words} onWidth={onTextWidth} pages={canPage} />}
          {/* The rest is in one sheet, by name. */}
          <Tool label={words.moreActions} onClick={() => setMore(true)}>
            <Icon name="ellipsis" />
          </Tool>
        </div>
      </div>
      {more && (
        <MoreSheet
          words={words}
          item={item}
          ai={ai}
          summary={summary}
          summing={summing}
          listen={contents && !margin ? listen : undefined}
          onListen={pressListen}
          whole={turnPage && !pages ? { on: item.page === 'read', run: turnPage } : undefined}
          translated={translation !== undefined}
          onTranslate={onTranslate}
          otd={otd}
          onSummarise={onSummarise}
          onOpenTodo={onOpenTodo}
          onCorrect={onCorrect}
          onClose={() => setMore(false)}
        />
      )}
      {margin && (
        <Outline
          key={item.id}
          words={words}
          chapters={chapters}
          text={text}
          minutes={item.minutes ?? 0}
          margin={margin}
          end={spoken.dir === 'rtl'}
          onPick={leaving}
        />
      )}
      {episode ? (
        <div
          ref={sheet}
          className={`relative mx-auto w-full px-5 pt-4 ${foot} ${whole ? 'max-w-[72rem] lg:grid lg:grid-cols-[22rem_minmax(0,1fr)] lg:gap-20 lg:px-12 lg:pt-10' : 'max-w-[var(--read-width,38rem)] lg:px-8 lg:pt-6'}`}
        >
          {/* Beside the text on a computer, where it stays in view: what is heard and what is said go on together. */}
          <header className={`mx-auto w-full max-w-96 ${whole ? 'lg:sticky lg:top-16 lg:self-start' : ''}`}>
            <Cover
              eager
              of={cover}
              className="mx-auto w-full max-w-[min(18rem,42dvh)] rounded-surface shadow-3 lg:max-w-[min(100%,46dvh)]"
            />
            <h1
              {...spoken}
              className="mt-7 font-serif text-[1.625rem] leading-[1.16] tracking-[-0.01em] break-words text-strong"
            >
              {translation?.title ?? item.title}
            </h1>
            <p className="mt-2 text-body text-default">
              {onSource ? (
                <button type="button" onClick={onSource} className="cursor-pointer text-left hover:underline">
                  {item.source}
                </button>
              ) : (
                item.source
              )}
            </p>
            <p className="mt-0.5 text-meta text-default">
              <time dateTime={item.published}>{date}</time>
              {item.author && item.author !== item.source ? ` · ${item.author}` : ''}
              {length ? ` · ${words.minutes(length)}` : ''}
              {item.paid && <Paid words={words} />}
            </p>
            <Episode words={words} item={item} />
          </header>
          <div
            className={`mx-auto w-full max-w-[var(--read-width,38rem)] min-w-0 max-lg:mt-8 ${whole ? 'lg:mx-0 lg:*:first:mt-0' : 'lg:mt-8'}`}
          >
            {body}
          </div>
        </div>
      ) : paged ? (
        <Pages key={item.id} words={words} onTurn={onTurn} onPast={goOn}>
          {article}
          {others}
        </Pages>
      ) : (
        <div ref={sheet} className={`mx-auto w-full max-w-[var(--read-width,38rem)] px-5 pt-4 lg:px-8 lg:pt-6 ${foot}`}>
          {article}
        </div>
      )}
      {!paged && others}
      {goOn && !paged && <PullOn onGo={goOn} />}
      {from?.id === item.id && (
        <WayBack
          words={words}
          onBack={() => {
            goToPlace(text.current!, from.place)
            setFrom(undefined)
          }}
          onClose={() => setFrom(undefined)}
        />
      )}
      {keptOpen && !keptOpen.wide && keptMenuOf(false)}
      <PhoneActions
        words={words}
        acts={mineTo && actsOn(item, words, mineTo)}
        episode={episode}
        how={how}
        onHighlight={pages ? undefined : () => setHow(true)}
        fade={!pages && !paged}
        away={on}
      />
    </div>
  )
}

/** On a phone the article's actions sit under the thumb, with their words (proposal A, "Come OpenTodo"): Keep,
 * Highlight (which says how: select a sentence), Later and Read, which goes back as Later does; pressed again on what is
 * read, it makes it unread and stays. */
function PhoneActions({
  words,
  acts = [],
  episode,
  how,
  onHighlight,
  fade,
  away,
}: {
  words: Words
  acts?: ReturnType<typeof actsOn>
  episode: boolean
  how: boolean
  /** Absent over the pages of a file: words are selected in its text. */
  onHighlight?: () => void
  /** The text goes on under the bar. */
  fade: boolean
  /** The person reads on: the bar leaves with the tools above, and is back with them. */
  away: boolean
}) {
  const actions: { label: string; icon: IconName; on?: boolean; off?: boolean; opens?: boolean; run: () => void }[] = [
    // Under the thumb the word says where it is; once kept, pressing it opens what the memory holds.
    ...acts.map((a) => ({
      ...a,
      label: a.id === 'read' ? (episode ? words.heard : words.isRead) : a.label,
      opens: a.id === 'keep' && a.on,
    })),
    ...(onHighlight ? [{ label: words.highlight, icon: 'highlighter' as const, run: onHighlight }] : []),
  ]
  return (
    <div
      data-phone-bar
      data-away={away && !how ? '' : undefined}
      data-reading
      className={`pointer-events-none fixed inset-x-0 bottom-0 z-bar transition-[translate,opacity] duration-(--duration-emphasis) ease-calm focus-within:translate-y-0 focus-within:opacity-100 motion-reduce:transition-none lg:hidden ${away && !how ? 'translate-y-full opacity-0' : ''}`}
    >
      {fade && <div aria-hidden="true" className="absolute inset-x-0 bottom-0 bar-fade" />}
      <div className="relative mx-auto flex max-w-[30rem] flex-col items-center gap-2 px-4 pb-[calc(1rem+env(safe-area-inset-bottom))]">
        {how && (
          <p role="status" className="rounded-full bg-pop px-3 py-1.5 text-hint text-default shadow-2">
            {words.highlightHow}
          </p>
        )}
        <div
          role="toolbar"
          aria-label={words.articleActions}
          className="pointer-events-auto flex w-full items-center rounded-full border border-soft bg-pop p-1 shadow-3"
        >
          {actions.map((a) => (
            <button
              key={a.icon}
              type="button"
              aria-pressed={a.opens ? undefined : a.on}
              aria-haspopup={a.opens && 'dialog'}
              disabled={a.off}
              onClick={a.run}
              className={`flex h-12 min-w-0 flex-1 cursor-pointer flex-col items-center justify-center gap-0.5 rounded-full text-hint select-none [-webkit-tap-highlight-color:transparent] disabled:cursor-default disabled:opacity-40 ${
                a.on ? 'bg-accent-soft text-accent' : 'text-muted'
              }`}
            >
              <Icon name={a.icon} size="md" className={a.on && a.icon === 'bookmark' ? 'fill-current' : ''} />
              <span className="max-w-full truncate">{a.label}</span>
            </button>
          ))}
        </div>
      </div>
    </div>
  )
}

/** How much of the article has gone by, 0 to 100, and whether the person is reading on, down the page, rather than looking
 * for a tool: the page scrolls on a phone, the article's own pane on a computer. */
function useReadSoFar(id: number): { id: number; read: number; on: boolean } {
  const [at, setAt] = useState({ id, read: 0, on: false })
  useEffect(() => {
    // A new article starts at its top.
    // oxlint-disable-next-line react/set-state-in-effect
    setAt({ id, read: 0, on: false })
    let last = 0
    const scrolled = (e: Event) => {
      const el = e.target instanceof HTMLElement ? e.target : document.scrollingElement
      if (!el || (e.target instanceof HTMLElement && !el.matches('article'))) return
      const room = el.scrollHeight - el.clientHeight
      const read = room > 0 ? Math.min(100, Math.round((el.scrollTop / room) * 100)) : 0
      const by = el.scrollTop - last
      last = el.scrollTop
      // Small moves say nothing; near the top and at the end the tools are there.
      setAt((was) => {
        const on = el.scrollTop < 96 || read > 98 ? false : Math.abs(by) < 4 ? was.on : by > 0
        return was.read === read && was.on === on ? was : { id, read, on }
      })
    }
    document.addEventListener('scroll', scrolled, { capture: true, passive: true })
    return () => document.removeEventListener('scroll', scrolled, { capture: true })
  }, [id])
  return at
}

/** Whether an article that scrolls is at its very end. */
function atEnd(text: HTMLElement | null): boolean {
  const pane = text?.closest('article')
  const own = pane && pane.scrollHeight > pane.clientHeight + 1 && getComputedStyle(pane).overflowY === 'auto'
  const el = own ? pane : document.scrollingElement
  return !!el && el.scrollTop + el.clientHeight >= el.scrollHeight - 2
}

/** The swipes of a finger, mostly sideways and further than 80 px: from the left edge, the first 24 px, one goes back, as
 * with a phone's own gesture; from anywhere else to the next article of the list or the one before, which comes in from
 * that side. What scrolls sideways, or is dragged, keeps its own swipes, and so does a selection. */
function useSwipes(
  sheet: RefObject<HTMLDivElement | null>,
  id: number,
  { onBack, steps }: { onBack: () => void; steps?: { next?: () => void; previous?: () => void } },
) {
  const start = useRef<{ x: number; y: number; id: number; edge: boolean } | null>(null)
  const from = useRef(0)
  useLayoutEffect(() => {
    const side = from.current
    from.current = 0
    if (side && !window.matchMedia?.('(prefers-reduced-motion: reduce)').matches)
      sheet.current?.animate?.([{ translate: `${side * 3}rem 0`, opacity: 0 }, {}], {
        duration: 200,
        easing: 'ease-out',
      })
  }, [id, sheet])
  return {
    onPointerDown: (e: PointerEvent) => {
      const edge = e.clientX < 24
      start.current =
        e.pointerType === 'touch' && e.isPrimary && (edge || !swipesItself(e.target as Element, e.currentTarget))
          ? { x: e.clientX, y: e.clientY, id: e.pointerId, edge }
          : null
    },
    onPointerUp: (e: PointerEvent) => {
      const s = start.current
      start.current = null
      if (!s || s.id !== e.pointerId) return
      const dx = e.clientX - s.x
      if (Math.abs(dx) <= 80 || Math.abs(e.clientY - s.y) >= Math.abs(dx) / 2) return
      if (!s.edge && !(window.getSelection()?.isCollapsed ?? true)) return
      const go = s.edge ? (dx > 0 ? onBack : undefined) : dx < 0 ? steps?.next : steps?.previous
      if (!go) return
      navigator.vibrate?.(8)
      if (!s.edge) from.current = dx < 0 ? 1 : -1
      go()
    },
    onPointerCancel: () => {
      start.current = null
    },
  }
}

/** Whether something under the finger, up to the page, scrolls sideways or is moved by it. */
function swipesItself(at: Element | null, page: Element) {
  for (let el = at; el && el !== page; el = el.parentElement) {
    if (el.matches('input, textarea, select, video, audio, iframe, [role=slider], [role=dialog], dialog')) return true
    if (el.scrollWidth > el.clientWidth + 1 && /auto|scroll/.test(getComputedStyle(el).overflowX)) return true
  }
  return false
}

/** The article before and the next of the list, and between them how many are left to read. */
function Steps({ words, steps }: { words: Words; steps: { left: number; next?: () => void; previous?: () => void } }) {
  const [next, previous] = [useKeyOf('nextArticle'), useKeyOf('previousArticle')]
  return (
    <div className="flex items-center">
      <Tool
        label={words.shortcuts.previousArticle}
        shortcut={previous}
        disabled={!steps.previous}
        onClick={() => steps.previous?.()}
      >
        <Icon name="chevron-left" />
      </Tool>
      {steps.left > 0 && (
        <span className="px-1 text-meta text-muted tabular-nums" data-tip={words.leftToRead(steps.left)}>
          <span aria-hidden>{steps.left}</span>
          <span className="sr-only">{words.leftToRead(steps.left)}</span>
        </span>
      )}
      <Tool label={words.shortcuts.nextArticle} shortcut={next} disabled={!steps.next} onClick={() => steps.next?.()}>
        <Icon name="chevron-right" />
      </Tool>
    </div>
  )
}

function Tool({
  label,
  pressed,
  expanded,
  disabled,
  className = '',
  shortcut,
  onClick,
  children,
}: {
  label: string
  /** The key that does the same, shown after the name. */
  shortcut?: string
  pressed?: boolean
  /** For one that opens a menu: whether it is open. */
  expanded?: boolean
  disabled?: boolean
  className?: string
  onClick: () => void
  children: ReactNode
}) {
  return (
    <Button
      variant="ghost"
      size="sm"
      className={`ui-btn--icon ${className}`}
      aria-label={label}
      data-tip={label}
      aria-keyshortcuts={shortcut}
      aria-pressed={pressed}
      aria-expanded={expanded}
      disabled={disabled}
      onClick={onClick}
    >
      {children}
    </Button>
  )
}

/** What was kept on the same topic, under the article's facts, in one line that opens: reading starts at once for who
 * wants to. In it the closest kept thing's first highlight and note, then every close kept article. */
function Known({ words, known, onOpen }: { words: Words; known: Kept[]; onOpen?: (id: number) => void }) {
  const first = known[0]
  const mark = first.marks.find((m) => m.note) ?? first.marks[0]
  return (
    <details className="group mt-5 rounded-card open:bg-sunken open:p-4">
      <summary className="flex cursor-pointer list-none items-center gap-2 text-meta text-muted hover:text-strong max-lg:min-h-11 [&::-webkit-details-marker]:hidden">
        <Icon name="library" size="xs" />
        {words.keptOnTopic(known.length)}
        <Icon
          name="chevron-right"
          size="xs"
          className="transition-transform group-open:rotate-90 motion-reduce:transition-none"
        />
      </summary>
      <div className="mt-3 flex flex-col gap-3">
        {mark ? (
          <>
            <blockquote className="border-l-2 border-accent pl-3 font-serif text-[calc(1.0625rem*var(--read-scale,1))] leading-[1.6] text-strong">
              {mark.quote}
            </blockquote>
            {mark.note && (
              <p className="flex items-start gap-1.5 text-meta text-muted">
                <Icon name="pencil" size="xs" className="mt-0.5 shrink-0" />
                {mark.note}
              </p>
            )}
          </>
        ) : (
          first.note && <p className="text-meta text-muted">{first.note}</p>
        )}
        {onOpen && (
          <ul aria-label={words.knownOpen} className="flex flex-col">
            {known.map((k) => (
              <li key={k.id}>
                <button
                  type="button"
                  onClick={() => onOpen(k.id)}
                  className="flex min-h-9 w-full cursor-pointer items-center gap-2 rounded-control text-left text-meta text-default hover:bg-hover hover:text-strong"
                >
                  <span className="min-w-0 flex-1 truncate">{k.title}</span>
                  <span className="shrink-0 text-faint">{k.source}</span>
                  <Icon name="arrow-right" size="xs" className="shrink-0 text-muted" />
                </button>
              </li>
            ))}
          </ul>
        )}
      </div>
    </details>
  )
}

/** Says that the text is a translation, whose, and how far it is. */
function Translated({
  words,
  at,
  into,
  onInto,
  onOriginal,
}: {
  words: Words
  at: Translation | null
  into: TranslationChoice
  onInto?: (choice: TranslationChoice) => void
  onOriginal: () => void
}) {
  const whole = !!at && at.translated >= at.total
  return (
    <div className="mt-3 flex flex-wrap items-center gap-x-3 text-meta text-muted">
      <span role="status" className="flex items-center gap-1.5">
        <Icon name="languages" size="xs" />
        {whole ? words.translatedBy(at.by) : words.translating(at ? Math.floor((100 * at.translated) / at.total) : 0)}
      </span>
      <Button variant="link" size="sm" className="min-h-11 md:min-h-8" onClick={onOriginal}>
        {words.showOriginal}
      </Button>
      {onInto && (
        <LanguageSelect
          words={words}
          choices={translationChoices}
          className="ui-input--quiet -ml-2.5 min-w-0 max-lg:min-h-11"
          aria-label={words.translateInto}
          value={into}
          onChoose={onInto}
        />
      )}
    </div>
  )
}

/** The article's other actions on a phone, by name, from the bottom where the thumb is: what the bar above the article
 * holds on a computer. An action closes it. */
function MoreSheet({
  words,
  item,
  ai,
  summary,
  summing,
  listen,
  onListen,
  whole,
  translated,
  onTranslate,
  otd,
  onSummarise,
  onOpenTodo,
  onCorrect,
  onClose,
}: {
  words: Words
  item: Item
  ai: boolean
  summary?: string
  summing?: boolean
  /** Hearing the article, or pausing it, when the bar has no room for it. */
  listen?: { label: string; on: boolean }
  onListen: () => void
  /** Its whole text from its page, or the feed's again. */
  whole?: { on: boolean; run: () => void }
  translated: boolean
  onTranslate?: () => void
  otd?: OTDItem
  onSummarise: () => void
  onOpenTodo?: () => void
  onCorrect?: (more: boolean) => void
  onClose: () => void
}) {
  const row =
    'flex min-h-9 w-full cursor-pointer items-center gap-3 rounded-control px-2 pointer-coarse:min-h-12 max-lg:min-h-12 text-left text-body text-default no-underline hover:bg-hover'
  const after = (run: () => void) => () => {
    onClose()
    run()
  }
  const lining = useQueueActions(words, item)
  const layOn = useLayOn()
  const acts: { icon: IconName; label: string; run: () => void; on?: boolean; off?: boolean }[] = [
    ...(listen ? [{ ...listen, icon: 'headphones' as const, run: after(onListen) }] : []),
    ...(ai
      ? [
          {
            icon: 'sparkles' as const,
            label: words.summarise,
            on: summary !== undefined,
            off: summing,
            run: after(onSummarise),
          },
        ]
      : []),
    ...(ai && onTranslate && item.content
      ? [
          {
            icon: 'languages' as const,
            label: translated ? words.showOriginal : words.translate,
            run: after(onTranslate),
          },
        ]
      : []),
    ...(whole
      ? [{ icon: 'file-text' as const, label: whole.on ? words.pageBack : words.pageTake, run: after(whole.run) }]
      : []),
    ...lining.map((a) => ({ ...a, run: after(a.run) })),
    ...(layOn
      ? [
          {
            icon: 'lamp-desk' as const,
            label: words.tables.lay,
            run: after(() => layOn({ what: { items: [item.id] } })),
          },
        ]
      : []),
    ...(otd?.linked && !(otd.sent && otd.task)
      ? [{ icon: 'list-checks' as const, label: words.otdSend, run: after(() => onOpenTodo?.()) }]
      : []),
    ...(onCorrect
      ? [
          {
            icon: 'thumbs-up' as const,
            label: words.moreLikeThis,
            on: item.said === true,
            run: after(() => onCorrect(true)),
          },
          {
            icon: 'thumbs-down' as const,
            label: words.lessLikeThis,
            on: item.said === false,
            run: after(() => onCorrect(false)),
          },
        ]
      : []),
  ]
  return (
    <Dialog title={item.title} words={words} onClose={onClose} menu>
      <ul className="-mx-2 max-lg:-mt-2">
        {acts.map((a) => (
          <li key={a.label}>
            <button type="button" aria-pressed={a.on} disabled={a.off} onClick={a.run} className={row}>
              <Icon
                name={a.icon}
                size="sm"
                className={a.on ? `text-accent ${a.icon.startsWith('thumbs') ? 'fill-current' : ''}` : 'text-muted'}
              />
              {a.label}
            </button>
          </li>
        ))}
        {otd?.linked && otd.sent && otd.task && (
          <li>
            <a href={otd.task} target="_blank" rel="noopener noreferrer" onClick={onClose} className={row}>
              <Icon name="list-checks" size="sm" className="text-accent" />
              {words.otdSent}
            </a>
          </li>
        )}
        {originalOf(item) && (
          <li>
            <a href={originalOf(item)} target="_blank" rel="noopener noreferrer" onClick={onClose} className={row}>
              <Icon name="external-link" size="sm" className="text-muted" />
              {words.openOriginal}
            </a>
          </li>
        )}
      </ul>
    </Dialog>
  )
}
