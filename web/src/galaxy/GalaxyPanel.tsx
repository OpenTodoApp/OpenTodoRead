import { useMemo, useState, type ReactNode } from 'react'
import type { Galaxy, GalaxyStar, Item } from '../api'
import type { Words } from '../i18n/words'
import { Tick } from '../reader/choosing'
import { levels } from '../reader/collections'
import { CollectMenu } from '../reader/DecideMenus'
import { Dialog } from '../reader/Dialog'
import { EntryBar } from '../reader/EntryBar'
import { minutesOf } from '../reader/episodes'
import type { Decide } from '../reader/ItemRow'
import { KeptMenu } from '../reader/KeptMenu'
import { NewCollection } from '../reader/NewCollection'
import { lead } from '../reader/plain'
import { stateOf } from '../reader/state'
import type { Bulk } from '../reader/SelectionBar'
import { small } from '../podcasts/Cover'
import { Button, hueOf, Icon, SegmentedControl } from '../ui'
import { decidable, itemOf, MANY } from './entries'
import { isOf, isShown, isUnread, type By, type Group, type Shown, type StarHue } from './sky'

/** How many articles a list beside the map shows, and how many more each time. */
export const LISTED = 60

/** What changes articles from the map: says whether it was done. */
export type Change = (ids: number[], bulk: Bulk) => Promise<boolean>

export type Shared = {
  words: Words
  lang: string
  hues: Map<number, StarHue>
  /** Those selected, while the person selects. */
  picked: ReadonlySet<number> | null
  onPick: (s: GalaxyStar) => void
  onGo: (s: GalaxyStar) => void
  /** The pointer is over a star's row. */
  onOver: (id: number | null) => void
}

/** What the map is by: its themes, the collections, or the sources, each a world of its articles. */
export function ByControl({ words, by, onBy }: { words: Words; by: By; onBy: (by: By) => void }) {
  return (
    <div className="px-4 pb-2 lg:px-2 lg:pt-4">
      <SegmentedControl
        label={words.galaxy.by}
        className="w-full max-lg:*:min-h-11"
        value={by}
        onChange={onBy}
        options={(['theme', 'collection', 'source'] as const).map((id) => ({ id, label: words.galaxy.kinds[id] }))}
      />
    </div>
  )
}

/** The groups of a kind, the largest first. */
export function GroupList({
  words,
  lang,
  by,
  control,
  groups,
  free,
  shown,
  onGroup,
  onDraw,
}: {
  words: Words
  lang: string
  by: By
  /** What chooses the kind. */
  control: ReactNode
  groups: Group[]
  /** What is in no collection. */
  free: Group
  shown: Shown
  onGroup: (id: string) => void
  onDraw: () => void
}) {
  const w = words.galaxy
  const count = (g: Group) => (shown === 'all' ? g.articles : g[shown])
  const some = groups.filter((g) => count(g) > 0)
  if (by === 'collection' && count(free) > 0 && some.length > 0) some.push(free)
  return (
    <section className="pb-3 max-lg:pt-1 lg:px-2">
      {control}
      {by === 'collection' && groups.length === 0 && (
        <div className="flex flex-col items-start gap-3 px-5 py-4 lg:px-2">
          <p className="text-body text-muted">{w.noCollections}</p>
          <Button variant="primary" className="max-lg:min-h-11" onClick={onDraw}>
            <Icon name="lasso" />
            {w.draw}
          </Button>
        </div>
      )}
      <ul className="row-list max-lg:mx-2">
        {some.map((g) => (
          <li key={g.id}>
            <button
              type="button"
              onClick={() => onGroup(g.id)}
              className="flex min-h-9 w-full cursor-pointer items-center gap-2.5 rounded-control px-2 py-1.5 text-start text-body max-lg:px-3 hover:bg-hover max-lg:min-h-11"
            >
              <span
                aria-hidden="true"
                data-hue={g.hue}
                className={`size-2 shrink-0 rounded-full ${g.id === '' ? 'border border-strong' : 'bg-hue-solid'}`}
              />
              <span className={`min-w-0 flex-1 truncate ${g.id === '' ? 'text-muted' : 'text-strong'}`}>
                {g.name || w.unnamed}
              </span>
              {g.growing && (
                <span data-tip={w.growing} className="flex text-accent">
                  <Icon name="trending-up" label={w.growing} />
                </span>
              )}
              <span className="text-meta text-muted tabular-nums">{count(g).toLocaleString(lang)}</span>
            </button>
          </li>
        ))}
      </ul>
    </section>
  )
}

/** One group: what it holds, what is done to all of it, and what is close to it. */
export function GroupPanel({
  by,
  group,
  galaxy,
  shown,
  close,
  onBack,
  onGroup,
  onPickAll,
  onChange,
  onList,
  ...shared
}: Shared & {
  by: By
  group: Group | Group['inside'][number]
  galaxy: Galaxy
  shown: Shown
  /** What is close to a collection and not in it. */
  close: GalaxyStar[]
  onBack: () => void
  onGroup: (id: string) => void
  onPickAll: (ids: number[]) => void
  onChange: Change
  /** Opens the list of a collection, out of the map. */
  onList?: () => void
}) {
  const { words } = shared
  const w = words.galaxy
  const [naming, setNaming] = useState(false)
  // Only what is in sight is added together.
  const [looked, setLooked] = useState(5)
  const stars = useMemo(
    () => galaxy.stars.filter((s) => isOf(s, by, group.id)).sort((a, b) => b.published.localeCompare(a.published)),
    [galaxy, by, group.id],
  )
  const ids = (some: GalaxyStar[]) =>
    some
      .filter(decidable)
      .slice(0, MANY)
      .map((s) => s.id)
  const unread = ids(stars.filter(isUnread))
  const visible = stars.filter((s) => isShown(s, shown))
  const inside = 'inside' in group ? group.inside : []
  return (
    <>
      <Head words={words} onBack={onBack} title={group.name || w.unnamed}>
        <p className="text-meta text-muted">
          {[w.articles(group.articles), group.unread && w.unread(group.unread), group.kept && w.kept(group.kept)]
            .filter(Boolean)
            .join(' · ')}
        </p>
      </Head>
      <div className="flex flex-col gap-3 px-5 pb-4 lg:px-4">
        <div className={strip}>
          {unread.length > 0 && (
            <Button className="max-lg:min-h-11" onClick={() => void onChange(unread, { do: 'read' })}>
              <Icon name="check" />
              {w.markRead(unread.length)}
            </Button>
          )}
          {by === 'theme' && (
            <Button className="max-lg:min-h-11" onClick={() => setNaming(true)}>
              <Icon name="layers" />
              {w.collect}
            </Button>
          )}
          {onList && (
            <Button className="max-lg:min-h-11" onClick={onList}>
              <Icon name="library" />
              {w.openList}
            </Button>
          )}
          <Button className="max-lg:min-h-11" onClick={() => onPickAll(ids(visible))}>
            <Icon name="square-check" />
            {words.many.all}
          </Button>
        </div>
        {inside.length > 0 && (
          <div className={strip}>
            {inside.map((p) => (
              <button
                key={p.id}
                type="button"
                onClick={() => onGroup(p.id)}
                className="min-h-7 cursor-pointer rounded-chip bg-sunken px-2 py-0.5 text-meta text-default hover:bg-hover hover:text-strong max-lg:min-h-11 max-lg:px-3"
              >
                {p.name}
              </button>
            ))}
          </div>
        )}
      </div>
      <Section>
        <Stars
          key={close.length > 0 ? 'some' : 'all'}
          {...shared}
          stars={visible}
          first={close.length > 0 ? 5 : LISTED}
        />
      </Section>
      {close.length > 0 && (
        <Section
          title={w.close}
          action={
            <Button
              variant="link"
              size="sm"
              className="max-lg:min-h-11"
              onClick={() => void onChange(ids(close.slice(0, looked)), { do: 'label', label: group.id })}
            >
              {w.addAll(Math.min(looked, close.length))}
            </Button>
          }
        >
          <Stars
            {...shared}
            stars={close}
            first={looked}
            onMore={() => setLooked(LISTED)}
            onAdd={(s) => void onChange([s.id], { do: 'label', label: group.id })}
          />
        </Section>
      )}
      {naming && (
        <NewCollection
          words={words}
          name={(group.name.split(' · ')[0] ?? '').slice(0, 40)}
          onClose={() => setNaming(false)}
          onName={(label) => {
            setNaming(false)
            void onChange(ids(stars), { do: 'label', label })
          }}
        />
      )}
    </>
  )
}

/** One article: enough of it to decide, the decisions, and the way on to those most like it. */
export function StarPanel({
  star,
  item: known,
  near,
  collections,
  demo,
  onBack,
  onOpen,
  onChange,
  onCopy,
  onProblem,
  ...shared
}: Shared & {
  star: GalaxyStar
  /** What was asked of it, once it came. */
  item?: Item
  near: GalaxyStar[]
  collections: string[]
  demo: boolean
  onBack: () => void
  onOpen: () => void
  onChange: Change
  /** Its copy in the memory changed: gone, or in other collections. */
  onCopy: (to: Partial<Item>) => void
  onProblem: (problem: string) => void
}) {
  const { words, lang } = shared
  const w = words.galaxy
  const [filing, setFiling] = useState(false)
  const [copy, setCopy] = useState(false)
  const item = itemOf(star, known)
  const one = [star.id]
  const minutes = minutesOf(item)
  const excerpt = lead(item.summary)
  const decide: Decide = {
    selected: false,
    collections,
    onRead: () => void onChange(one, { do: stateOf(item) === 'read' ? 'new' : 'read' }),
    onLater: (_, until) => void onChange(one, until ? { do: 'later', until } : { do: 'new' }),
    onSkip: () => void onChange(one, { do: stateOf(item) === 'skipped' ? 'new' : 'skip' }),
    onKeep: () => void onChange(one, { do: 'keep' }),
    onCollect: (_, label, on) => onChange(one, { do: on ? 'label' : 'unlabel', label }),
    memory: {
      demo,
      onForgotten: () => onCopy({ kept: undefined }),
      onPlaced: (_, labels) => onCopy({ labels }),
      onProblem,
      onOpen,
    },
  }
  return (
    <>
      <div className="flex items-center justify-between gap-2 pt-3 pr-4 pl-2 max-lg:pt-0">
        <Back words={words} onBack={onBack} />
        {decidable(star) ? (
          <EntryBar item={item} words={words} lang={lang} decide={decide} atEnd />
        ) : (
          star.kept && (
            <span className="relative">
              <Button
                variant="ghost"
                size="sm"
                className="entry-key text-accent"
                aria-label={words.kept}
                aria-expanded={copy}
                onClick={() => setCopy(!copy)}
              >
                <Icon name="bookmark" size="sm" className="fill-current" />
              </Button>
              {copy && (
                <KeptMenu
                  keptId={star.kept}
                  demo={demo}
                  words={words}
                  wide={matchMedia('(min-width: 1024px)').matches}
                  onForgotten={decide.memory!.onForgotten.bind(null, item)}
                  onPlaced={(labels) => onCopy({ labels })}
                  onProblem={onProblem}
                  onClose={() => setCopy(false)}
                />
              )}
            </span>
          )
        )}
      </div>
      <div className="flex flex-col gap-3 px-5 pt-1 pb-4 lg:px-4">
        {item.picture && <Picture key={item.picture} src={item.picture} />}
        <p className="flex items-center gap-1.5 text-meta text-muted">
          <span
            aria-hidden="true"
            data-hue={shared.hues.get(star.id) ?? 'slate'}
            className="size-2 shrink-0 rounded-full bg-hue-solid"
          />
          <span className="truncate">{where(star, lang)}</span>
          {minutes ? <span className="shrink-0">· {words.minutes(minutes)}</span> : null}
        </p>
        <h2 className="font-serif text-title break-words text-strong">{star.title}</h2>
        {excerpt && excerpt !== star.title && (
          <p className="line-clamp-4 text-body text-default max-lg:line-clamp-2">{excerpt}</p>
        )}
        <div className="flex flex-wrap items-center gap-2">
          <Button variant="primary" className="max-lg:min-h-11" onClick={onOpen}>
            {w.open}
          </Button>
          {decidable(star) && (
            <Button className="max-lg:min-h-11" aria-haspopup="dialog" onClick={() => setFiling(true)}>
              <Icon name="layers" />
              {words.toCollection}
            </Button>
          )}
        </div>
        {item.labels.length > 0 && (
          <ul className="flex flex-wrap gap-1.5">
            {item.labels.map((l) => (
              <li
                key={l}
                data-hue={hueOf(l)}
                className="rounded-chip bg-hue-soft px-2 py-0.5 text-meta font-medium text-hue"
              >
                {levels(l)}
              </li>
            ))}
          </ul>
        )}
      </div>
      {near.length > 0 && (
        <Section title={w.near}>
          <Stars {...shared} stars={near} />
        </Section>
      )}
      {filing && (
        <Dialog title={words.toCollection} words={words} menu onClose={() => setFiling(false)}>
          <div className="-mx-2">
            <CollectMenu
              words={words}
              collections={collections}
              chosen={item.labels}
              onChoose={(c, on) => decide.onCollect(item, c, on)}
              onClose={() => setFiling(false)}
            />
          </div>
        </Dialog>
      )}
    </>
  )
}

function Picture({ src }: { src: string }) {
  const [missing, setMissing] = useState(false)
  if (missing) return null
  return (
    <img
      src={small(src)}
      alt=""
      decoding="async"
      onError={() => setMissing(true)}
      className="aspect-video w-full rounded-picture bg-sunken object-cover max-lg:hidden"
    />
  )
}

/** Articles of the map in a list: one goes to its star, or is ticked while the person selects. */
export function Stars({
  words,
  lang,
  hues,
  stars,
  first = LISTED,
  onMore,
  picked,
  onPick,
  onGo,
  onAdd,
  onOver,
}: Shared & {
  stars: GalaxyStar[]
  /** How many are shown at first. */
  first?: number
  onMore?: () => void
  /** Puts it in the collection looked at. */
  onAdd?: (s: GalaxyStar) => void
}) {
  const [most, setMost] = useState(first)
  return (
    <>
      <ul className="row-list flex flex-col max-lg:mx-2" onPointerLeave={() => onOver(null)}>
        {stars.slice(0, most).map((s) => {
          const ticks = picked && decidable(s)
          return (
            <li key={s.id} className="flex items-start gap-1">
              <button
                type="button"
                role={ticks ? 'checkbox' : undefined}
                aria-checked={ticks ? picked.has(s.id) : undefined}
                onClick={() => (ticks ? onPick(s) : onGo(s))}
                onPointerEnter={(e) => e.pointerType === 'mouse' && onOver(s.id)}
                className="flex min-h-11 w-full min-w-0 flex-1 cursor-pointer items-start gap-2.5 rounded-control px-2 py-2 text-start max-lg:px-3 hover:bg-hover"
              >
                {ticks ? (
                  <span className="relative size-5 shrink-0">
                    <Tick on={picked.has(s.id)} className="inset-0" />
                  </span>
                ) : (
                  <Mark star={s} hue={hues.get(s.id) ?? 'slate'} />
                )}
                <span className="min-w-0 flex-1">
                  <span className={`line-clamp-2 text-body ${s.read ? 'text-muted' : 'text-strong'}`}>{s.title}</span>
                  <span className="block truncate text-meta text-muted">{where(s, lang)}</span>
                </span>
              </button>
              {onAdd && !picked && (
                <Button
                  variant="ghost"
                  size="sm"
                  className="ui-btn--icon mt-1 shrink-0 max-lg:size-11"
                  aria-label={words.galaxy.add(s.title)}
                  data-tip={words.add}
                  onClick={() => onAdd(s)}
                >
                  <Icon name="plus" />
                </Button>
              )}
            </li>
          )
        })}
      </ul>
      {stars.length > most && (
        <Button
          variant="ghost"
          size="sm"
          className="mx-2 mt-1 text-muted max-lg:min-h-11"
          onClick={() => {
            setMost(most + LISTED)
            onMore?.()
          }}
        >
          {words.more}
        </Button>
      )}
    </>
  )
}

function where(s: GalaxyStar, lang: string) {
  const day = new Date(s.published).toLocaleDateString(lang, { day: 'numeric', month: 'short', year: 'numeric' })
  return s.source ? `${s.source} · ${day}` : day
}

/** Buttons one after the other: on a phone in one line that slides, so that the articles stay in sight. */
export const strip =
  'flex flex-wrap gap-2 max-lg:-mx-5 max-lg:flex-nowrap max-lg:overflow-x-auto max-lg:px-5 max-lg:[scrollbar-width:none] *:shrink-0'

const Back = ({ words, onBack }: { words: Words; onBack: () => void }) => (
  <Button
    variant="ghost"
    size="sm"
    className="ui-btn--icon shrink-0 max-lg:size-11"
    aria-label={words.galaxy.back}
    onClick={onBack}
  >
    <Icon name="arrow-left" />
  </Button>
)

export function Head({
  words,
  title,
  onBack,
  children,
}: {
  words: Words
  title: string
  onBack: () => void
  children: ReactNode
}) {
  return (
    <div className="flex items-start gap-1 pt-3 pr-4 pb-3 pl-2 max-lg:pt-0">
      <Back words={words} onBack={onBack} />
      <div className="flex min-w-0 flex-1 flex-col gap-1 max-lg:pt-2">
        <h2 className="text-title break-words text-strong">{title}</h2>
        {children}
      </div>
    </div>
  )
}

export function Section({ title, action, children }: { title?: string; action?: ReactNode; children: ReactNode }) {
  return (
    <section className="border-soft pb-3 lg:border-t lg:px-2 lg:pt-2 lg:first:border-t-0">
      {title && (
        <div className="flex items-center justify-between gap-2 px-5 pt-2 pb-1 lg:px-2">
          <h2 className="text-h3 text-strong">{title}</h2>
          {action}
        </div>
      )}
      {children}
    </section>
  )
}

/** A star as the map draws it. */
const Mark = ({ star, hue }: { star: GalaxyStar; hue: StarHue }) => (
  <span aria-hidden="true" data-hue={hue} className="mt-1 flex size-3 shrink-0 items-center justify-center">
    {star.kept ? (
      <span className="flex size-3 items-center justify-center rounded-full border-[1.5px] border-hue-solid">
        <span className="size-1.5 rounded-full bg-hue-solid" />
      </span>
    ) : (
      <span className={`rounded-full bg-hue-solid ${star.read ? 'size-1.5 opacity-60' : 'size-2'}`} />
    )}
  </span>
)
