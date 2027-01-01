import { useEffect, useState, type CSSProperties, type ReactNode } from 'react'
import { api, type Fits, type Item, type Piece } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { PlayKey } from '../player/Controls'
import { usePlayer, useShown } from '../player/usePlayer'
import { Cover, Glow } from '../podcasts/Cover'
import { Page } from '../podcasts/PodcastsPage'
import { CardSheet } from '../reader/CardSheet'
import { Episode } from '../reader/Episode'
import type { Decide } from '../reader/ItemRow'
import { MenuButton } from '../reader/MenuButton'
import { isEpisode } from '../reader/episodes'
import { Button, Icon, Problem, SegmentedControl } from '../ui'
import { keepAsked, lastAsked } from './asked'
import { another, takes, TIMES } from './choose'
import { Ribbon } from './Ribbon'
import type { Run, Sitting } from './sitting'
import { useSitting } from './useSitting'

type Shared = {
  words: Words
  lang: string
  /** Opens an article over the page. */
  onOpen: (item: Item) => void
  decide: (item: Item) => Decide
  /** Once it is over. */
  onToday: () => void
  /** Opens the sidebar on a phone. */
  onMenu: () => void
}

/** On a phone the one thing to press next lies under the thumb, over the bar. */
const underThumb =
  'max-lg:fixed max-lg:inset-x-4 max-lg:bottom-[calc(5.75rem+var(--player-room,0px)+env(safe-area-inset-bottom))] max-lg:z-bar'
const title = 'page-title'

/** What fits in the time a person has: how long, to read or to hear, and what there is for it; then where they are in it,
 * and its end. Nothing here counts the time that passes. */
export function TimePage(props: Shared & { load?: typeof api.sitting }) {
  const { sitting, run } = useSitting()
  if (!sitting) return null
  if (!run) return <Choose {...props} sitting={sitting} />
  if (run.at < run.pieces.length) return <Going {...props} sitting={sitting} run={run} />
  return <Over {...props} sitting={sitting} run={run} />
}

function Choose({
  words,
  onOpen,
  onMenu,
  sitting,
  load = api.sitting,
}: Shared & { sitting: Sitting; load?: typeof api.sitting }) {
  const w = words.time
  const [asked, setAsked] = useState(lastAsked)
  const [fits, setFits] = useState<Fits>()
  const [failed, setFailed] = useState(false)
  const { speed, plays } = useShown(usePlayer())
  const voice = plays.articles
  const { minutes, what } = asked
  useEffect(() => {
    let here = true
    // The slider goes through a few times before it stops.
    const t = setTimeout(
      () =>
        load(minutes, what, speed, voice).then(
          (f) => here && (setFits(f), setFailed(false)),
          () => here && setFailed(true),
        ),
      120,
    )
    return () => {
      here = false
      clearTimeout(t)
    }
  }, [load, minutes, what, speed, voice])
  function ask(change: Partial<typeof asked>) {
    const next = { ...asked, ...change }
    setAsked(next)
    keepAsked(next)
  }
  const at = TIMES.indexOf(minutes)
  const pieces = fits?.pieces ?? []
  return (
    <Page label={w.title(minutes)}>
      <header className="flex min-h-11 items-center gap-1 lg:-my-1">
        <h1 className={`${title} tabular-nums`}>{w.title(minutes)}</h1>
        <HelpLink words={words} page="time" topic={w.title(minutes)} className="me-auto" />
        <MenuButton words={words} onMenu={onMenu} />
      </header>
      <div className="mt-6 lg:mt-10">
        <input
          type="range"
          min={0}
          max={TIMES.length - 1}
          value={at}
          aria-label={w.howLong}
          aria-valuetext={w.minutes(minutes)}
          style={{ '--fill': `${(at / (TIMES.length - 1)) * 100}%` } as CSSProperties}
          onChange={(e) => ask({ minutes: TIMES[Number(e.target.value)] })}
          className="ui-range time-range block h-8 w-full cursor-pointer pointer-coarse:h-11"
        />
        <div aria-hidden="true" className="mt-1.5 flex justify-between text-meta tabular-nums select-none">
          {TIMES.map((t) => (
            <span
              key={t}
              className={`w-5 text-center whitespace-nowrap last:w-auto ${[5, 15, 30, 60, 120].includes(t) || t === minutes ? '' : 'max-lg:opacity-0'} ${t === minutes ? 'font-semibold text-strong' : 'text-muted'}`}
            >
              {t}
            </span>
          ))}
        </div>
      </div>
      <div className="mt-6 flex flex-wrap items-center justify-between gap-3">
        <SegmentedControl
          label={w.what}
          options={(['read', 'both', 'listen'] as const).map((id) => ({ id, label: w.kinds[id] }))}
          value={what}
          onChange={(what) => ask({ what })}
          className="max-lg:w-full max-lg:[&>button]:min-h-11"
        />
        <Button
          variant="primary"
          className={`rounded-full px-6 max-lg:min-h-12 max-lg:shadow-3 ${underThumb}`}
          disabled={!!fits && pieces.length === 0}
          onClick={() => {
            if (pieces.length === 0) return
            sitting.begin(pieces)
            if (pieces[0].as === 'read') onOpen(pieces[0].item)
          }}
        >
          {w.begin}
        </Button>
      </div>
      <Problem>{failed && words.offline}</Problem>
      {fits && !failed && (
        <section aria-live="polite" aria-label={w.minutes(takes(pieces))} className="mt-9">
          {pieces.length === 0 ? (
            <p className="part-title">{w.nothing}</p>
          ) : (
            <>
              <Ribbon pieces={pieces} minutes={minutes} />
              <ul className="mt-3 max-lg:pb-16">
                {pieces.map((p, i) => {
                  const other = another(pieces, fits.others, i, minutes)
                  return (
                    <Row key={p.item.id} piece={p} words={words}>
                      <Button
                        variant="ghost"
                        className={`ui-btn--icon size-11 text-muted ${other ? '' : 'invisible'}`}
                        aria-label={w.another(p.item.title)}
                        data-tip={w.another(p.item.title)}
                        onClick={() => other && setFits({ ...fits, ...other })}
                      >
                        <Icon name="rotate-cw" />
                      </Button>
                      <Button
                        variant="ghost"
                        className="ui-btn--icon -me-3 size-11 text-muted"
                        aria-label={w.remove(p.item.title)}
                        data-tip={w.remove(p.item.title)}
                        onClick={() => setFits({ ...fits, pieces: pieces.toSpliced(i, 1) })}
                      >
                        <Icon name="x" />
                      </Button>
                    </Row>
                  )
                })}
              </ul>
            </>
          )}
        </section>
      )}
    </Page>
  )
}

function Going({ words, onOpen, onMenu, sitting, run }: Shared & { sitting: Sitting; run: Run }) {
  const w = words.time
  const player = usePlayer()
  const { now } = useShown(player)
  const piece = run.pieces[run.at]
  const { item } = piece
  const hearing = piece.as === 'listen'
  const cover = { name: item.source, picture: item.picture }
  const last = run.at === run.pieces.length - 1
  function go(at: number) {
    sitting.go(at)
    if (run.pieces[at].as === 'read') onOpen(run.pieces[at].item)
  }
  function next() {
    sitting.next()
    const after = run.pieces[run.at + 1]
    if (after?.as === 'read') onOpen(after.item)
  }
  const leave = (
    <Button variant="ghost" className="max-lg:min-h-11" onClick={() => (hearing && player?.close(), sitting.end())}>
      {w.leave}
    </Button>
  )
  return (
    <Page label={w.minutes(takes(run.pieces))} glow={hearing && <Glow key={item.id} of={cover} />}>
      <header className="flex min-h-11 items-center gap-1 lg:-my-1">
        <h1 className={`${title} me-auto`}>{w.minutes(takes(run.pieces))}</h1>
        <MenuButton words={words} onMenu={onMenu} />
      </header>
      <Ribbon pieces={run.pieces} done={run.done} label={lineOf(run, words)} className="mt-5 h-2 gap-1" />
      {hearing && (
        <section aria-label={item.title} className="mt-8 grid items-center gap-7 lg:grid-cols-[18rem_1fr] lg:gap-12">
          <Cover eager of={cover} className="mx-auto w-full max-w-64 rounded-surface shadow-3 lg:max-w-none" />
          <div className="min-w-0">
            <p className="truncate text-meta text-default">{item.source}</p>
            <h2 className="mt-2 line-clamp-4 font-serif text-[1.625rem] leading-[1.14] tracking-[-0.01em] text-strong lg:text-[2.25rem]">
              {item.title}
            </h2>
            <div className="max-w-[30rem]">
              <Episode words={words} item={item} />
              {!isEpisode(item) && now?.item.id !== item.id && (
                <div className="mt-6">
                  <PlayKey big words={words} state="paused" onPlay={() => sitting.go(run.at)} onPause={() => {}} />
                </div>
              )}
            </div>
            <div className="mt-6 flex flex-wrap items-center gap-2">
              <Button className="rounded-full px-5 max-lg:min-h-11" onClick={next}>
                {last ? w.finish : w.onTo}
              </Button>
              {leave}
            </div>
          </div>
        </section>
      )}
      <ol className={hearing ? 'mt-10' : 'mt-3 max-lg:pb-20'}>
        {run.pieces.map((p, i) =>
          hearing && i <= run.at ? null : (
            <Row key={p.item.id} piece={p} words={words} here={i === run.at} quiet={i < run.at} onPress={() => go(i)}>
              {run.done[i] >= 1 && <Icon name="check" className="text-accent" label={words.library.read('')} />}
            </Row>
          ),
        )}
      </ol>
      {!hearing && (
        <div className={`mt-6 flex items-center gap-2 ${underThumb}`}>
          <Button
            variant="primary"
            className="rounded-full px-6 max-lg:min-h-12 max-lg:flex-1 max-lg:shadow-3"
            onClick={() => go(run.at)}
          >
            {words.goOn}
          </Button>
          <span className="rounded-full max-lg:bg-surface max-lg:shadow-3 max-lg:[&>button]:min-h-12">{leave}</span>
        </div>
      )}
    </Page>
  )
}

function Over({ words, lang, decide, onToday, onMenu, sitting, run }: Shared & { sitting: Sitting; run: Run }) {
  const w = words.time
  const [sheet, setSheet] = useState<number>()
  const chosen = run.pieces.find((p) => p.item.id === sheet)?.item
  const over = w.over(takes(run.pieces))
  return (
    <Page label={over}>
      <header className="flex min-h-11 items-center gap-1 lg:-my-1">
        <h1 className={`${title} me-auto`}>{over}</h1>
        <MenuButton words={words} onMenu={onMenu} />
      </header>
      <Ribbon pieces={run.pieces} done={run.done} label={lineOf(run, words)} className="mt-6 h-2 gap-1" />
      <div className="mt-7 flex flex-wrap items-center gap-2">
        <Button
          variant="primary"
          className="rounded-full px-6 max-lg:min-h-11"
          onClick={() => {
            sitting.end()
            onToday()
          }}
        >
          {words.done}
        </Button>
        <Button variant="ghost" className="max-lg:min-h-11" onClick={sitting.end}>
          {w.more}
        </Button>
      </div>
      <ol className="mt-6">
        {run.pieces.map((p, i) => (
          <Row key={p.item.id} piece={p} words={words} quiet={run.done[i] < 1}>
            {run.done[i] >= 1 && <Icon name="check" className="text-accent" label={words.library.read('')} />}
            <Button
              variant="ghost"
              className="ui-btn--icon -me-3 ms-1 size-11 text-muted"
              aria-label={words.decisions(p.item.title)}
              aria-haspopup="dialog"
              onClick={() => setSheet(p.item.id)}
            >
              <Icon name="ellipsis" />
            </Button>
          </Row>
        ))}
      </ol>
      {chosen && (
        <CardSheet
          item={chosen}
          words={words}
          lang={lang}
          reasons={[]}
          decide={decide(chosen)}
          onClose={() => setSheet(undefined)}
        />
      )}
    </Page>
  )
}

/** What the line says: how many of its minutes were read or heard. */
const lineOf = ({ pieces, done }: Run, words: Words) =>
  words.time.line(Math.round(pieces.reduce((n, p, i) => n + p.minutes * done[i], 0)), takes(pieces))

/** One thing to do in the time there is. */
function Row({
  piece: { item, as, minutes, of, why },
  words,
  here = false,
  quiet = false,
  onPress,
  children,
}: {
  piece: Piece
  words: Words
  /** The one the person is at. */
  here?: boolean
  /** It is behind. */
  quiet?: boolean
  onPress?: () => void
  children?: ReactNode
}) {
  const w = words.time
  return (
    <li
      data-hue="violet"
      aria-current={here ? 'step' : undefined}
      className={`relative flex items-center gap-4 border-b border-soft py-4 last:border-b-0 ${here ? '-mx-3 rounded-card border-transparent bg-selected-row px-3' : ''}`}
    >
      {/* An article without a picture is only words, as everywhere; an episode has its cover. */}
      {(item.picture || isEpisode(item)) && (
        <Cover
          of={{ name: item.source, picture: item.picture }}
          className={`size-14 rounded-card ${quiet ? 'opacity-60' : ''}`}
        />
      )}
      <div className="min-w-0 flex-1">
        <p className="flex min-w-0 items-center gap-1 text-meta text-muted">
          <Icon
            name={as === 'listen' ? 'headphones' : 'book-open'}
            size="xs"
            label={w.kinds[as]}
            className={as === 'listen' ? 'text-hue' : 'text-accent'}
          />
          <span className="truncate">{item.source}</span>
          <span className="shrink-0">· {of ? w.part(minutes, of) : words.minutes(minutes)}</span>
          {why !== 'new' && <span className="shrink-0 max-lg:hidden">· {w.why[why]}</span>}
        </p>
        <h3 className={`mt-1 font-serif text-[1.1875rem] leading-snug ${quiet ? 'text-muted' : 'text-strong'}`}>
          {onPress ? (
            <button
              type="button"
              onClick={onPress}
              className="line-clamp-2 cursor-pointer text-start outline-none after:absolute after:inset-0 after:rounded-card hover:underline focus-visible:after:outline-2 focus-visible:after:outline-focus"
            >
              {item.title}
            </button>
          ) : (
            <span className="line-clamp-2">{item.title}</span>
          )}
        </h3>
      </div>
      {children && <div className="flex shrink-0 items-center">{children}</div>}
    </li>
  )
}
