import { useMemo, type ReactNode } from 'react'
import type { Galaxy, GalaxyTheme, Leaning, World, Worlds } from '../api'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import { decidable, MANY } from './entries'
import { Head, LISTED, Section, Stars, strip, type Change, type Shared } from './GalaxyPanel'
import { isShown, isUnread, nameOf, type Group, type Shown, type StarHue } from './sky'
import { twins } from './worlds'

const firstUp = (s: string) => (/^\p{Ll}\p{Lu}/u.test(s) ? s : s.charAt(0).toLocaleUpperCase() + s.slice(1))

/** What the map of the sources says: which carry the same news, what leans on few of them, what they hardly write about,
 * and each of them. */
export function WorldList({
  words,
  lang,
  control,
  worlds,
  groups,
  picked,
  shown,
  onWorld,
  onPick,
  onFar,
  onSubject,
}: {
  words: Words
  lang: string
  control: ReactNode
  worlds: Worlds
  groups: Group[]
  /** Those selected: while there are some, the list is of them. */
  picked?: ReadonlySet<string>
  shown: Shown
  onWorld: (id: string) => void
  onPick: (ids: string[]) => void
  onFar: (id: string) => void
  /** Searches the web for sources on a subject; absent on the demo. */
  onSubject?: (about: string) => void
}) {
  const w = words.galaxy.worlds
  const pairs = useMemo(() => twins(worlds), [worlds])
  const nameOfLean = (l: Leaning) => l.collection ?? firstUp(l.names.join(' · '))
  const count = (g: Group) => (shown === 'all' ? g.articles : g[shown])
  const some = groups.filter((g) => (picked ? picked.has(g.id) : shown === 'all' || count(g) > 0))
  const say = (l: Leaning) => {
    const [a, b] = l.sources
    const who = !a ? w.nobody : !b ? w.only(a.name) : w.onlyTwo(a.name, b.name)
    return l.kept ? `${who} · ${words.galaxy.kept(l.kept)}` : who
  }
  return (
    <div className="pb-3 max-lg:pt-1">
      {control}
      {!picked && pairs.length > 0 && (
        <Section title={w.twins}>
          <ul className="row-list max-lg:mx-2">
            {pairs.map((p) => (
              <li key={p.of.id + p.in.id}>
                <Row
                  title={p.of.name === p.in.name ? p.of.name : `${p.of.name} · ${p.in.name}`}
                  say={p.of.name === p.in.name ? w.twice : w.twin(p.share, p.of.name)}
                  onClick={() => onPick([p.of.id, p.in.id])}
                />
              </li>
            ))}
          </ul>
        </Section>
      )}
      {!picked && worlds.leaning.length > 0 && (
        <Section title={w.leaning}>
          <ul className="row-list max-lg:mx-2">
            {worlds.leaning.map((l) => (
              <li key={l.collection ?? l.themes.join()} className="flex items-center gap-1">
                <Row
                  title={nameOfLean(l)}
                  say={say(l)}
                  onClick={
                    l.sources.length === 0
                      ? undefined
                      : () => (l.sources.length === 1 ? onWorld(l.sources[0].id) : onPick(l.sources.map((s) => s.id)))
                  }
                />
                {onSubject && (
                  <Button
                    variant="ghost"
                    size="sm"
                    className="ui-btn--icon shrink-0 max-lg:size-11"
                    aria-label={w.search(nameOfLean(l))}
                    data-tip={w.searchMore}
                    onClick={() => onSubject(l.collection ?? l.names.join(' '))}
                  >
                    <Icon name="plus" />
                  </Button>
                )}
              </li>
            ))}
          </ul>
        </Section>
      )}
      {!picked && worlds.far.length > 0 && (
        <Section title={w.far}>
          <ul className="flex flex-wrap gap-2 px-5 py-1 lg:px-2">
            {worlds.far.map((f) => (
              <li key={f.id}>
                <Button size="sm" className="rounded-full max-lg:min-h-11" onClick={() => onFar(f.id)}>
                  <Icon name="plus" size="xs" />
                  {f.name}
                </Button>
              </li>
            ))}
          </ul>
        </Section>
      )}
      <Section title={picked ? words.selectedN(picked.size) : w.all}>
        <ul className="row-list max-lg:mx-2">
          {some.map((g) => (
            <li key={g.id}>
              <button
                type="button"
                onClick={() => onWorld(g.id)}
                className="flex min-h-9 w-full cursor-pointer items-center gap-2.5 rounded-control px-2 py-1.5 text-start text-body max-lg:px-3 hover:bg-hover max-lg:min-h-11"
              >
                <span
                  aria-hidden="true"
                  data-hue={g.hue}
                  className={`size-2 shrink-0 rounded-full ${g.articles ? 'bg-hue-solid' : 'border border-strong'}`}
                />
                <span className={`min-w-0 flex-1 truncate ${g.articles ? 'text-strong' : 'text-muted'}`}>{g.name}</span>
                <span className="text-meta text-muted tabular-nums">
                  {count(g) > 0 && count(g).toLocaleString(lang)}
                </span>
              </button>
            </li>
          ))}
        </ul>
      </Section>
    </div>
  )
}

function Row({ title, say, onClick }: { title: string; say: string; onClick?: () => void }) {
  const inside = (
    <>
      <span className="line-clamp-2 text-body text-strong">{title}</span>
      <span className="text-meta text-muted">{say}</span>
    </>
  )
  const className = 'flex min-h-11 min-w-0 flex-1 flex-col rounded-control px-2 py-2 text-start max-lg:px-3'
  if (!onClick) return <div className={className}>{inside}</div>
  return (
    <button type="button" onClick={onClick} className={`w-full cursor-pointer hover:bg-hover ${className}`}>
      {inside}
    </button>
  )
}

/** One source: what it writes about, which others are like it, what would go with it, and its articles. */
export function WorldPanel({
  world,
  worlds,
  group,
  galaxy,
  shown,
  tools,
  onBack,
  onWorld,
  onTheme,
  onChange,
  onList,
  themeHues,
  ...shared
}: Shared & {
  world: World
  worlds: Worlds
  group: Group
  /** The galaxy with its stars in the worlds. */
  galaxy: Galaxy
  shown: Shown
  /** What changes the source itself. */
  tools: ReactNode
  onBack: () => void
  onWorld: (id: string) => void
  onTheme: (id: number) => void
  onChange: Change
  onList: () => void
  themeHues: Map<number, StarHue>
}) {
  const { words } = shared
  const w = words.galaxy
  const themes = new Map(galaxy.themes.map((t) => [t.id, t]))
  const called = (id: number) => {
    const t = themes.get(id)
    return t && t.names.length > 0 ? nameOf(t as GalaxyTheme).split(' · ')[0] : ''
  }
  const stars = useMemo(
    () =>
      galaxy.stars
        .filter((s) => s.sourceId === world.id && isShown(s, shown))
        .sort((a, b) => b.published.localeCompare(a.published)),
    [galaxy, world.id, shown],
  )
  const unread = stars
    .filter((s) => isUnread(s) && decidable(s))
    .slice(0, MANY)
    .map((s) => s.id)
  // What it writes about now and then says little of it.
  const about = world.themes
    .filter((t, i) => t.names.length > 0 && (i === 0 || t.articles >= world.articles * 0.05))
    .slice(0, 4)
  const alone = worlds.leaning.filter((l) => l.sources.length === 1 && l.sources[0].id === world.id)
  const facts = [
    ...(alone.length > 0 ? [w.worlds.alone(alone.flatMap((l) => l.collection ?? l.names.slice(0, 3)).join(', '))] : []),
    ...(world.elsewhere > 0 ? [w.worlds.elsewhere(world.elsewhere, world.recent)] : []),
    ...(world.articles === 0 ? [w.worlds.empty] : []),
  ]
  return (
    <>
      <Head words={words} onBack={onBack} title={world.name}>
        <p className="text-meta text-muted">
          {[
            world.folder,
            world.articles > 0 && w.articles(world.articles),
            group.unread > 0 && w.unread(group.unread),
            group.kept > 0 && w.kept(group.kept),
          ]
            .filter(Boolean)
            .join(' · ')}
        </p>
      </Head>
      <div className="flex flex-col gap-4 px-5 pb-4 lg:px-4">
        {tools}
        {about.length > 0 && (
          <div className="flex flex-col gap-2">
            <div aria-hidden="true" className="flex h-2 gap-0.5 overflow-hidden rounded-full bg-sunken">
              {about.map((t) => (
                <span
                  key={t.id}
                  data-hue={themeHues.get(t.id) ?? 'slate'}
                  className="bg-hue-solid"
                  style={{ width: `${(t.articles / world.articles) * 100}%` }}
                />
              ))}
            </div>
            <ul className="flex flex-wrap gap-x-1 gap-y-0.5" aria-label={w.worlds.writes}>
              {about.map((t) => (
                <li key={t.id}>
                  <button
                    type="button"
                    onClick={() => onTheme(t.id)}
                    className="flex min-h-7 cursor-pointer items-center gap-1.5 rounded-control px-1.5 text-meta text-default hover:bg-hover hover:text-strong max-lg:min-h-11"
                  >
                    <span
                      aria-hidden="true"
                      data-hue={themeHues.get(t.id) ?? 'slate'}
                      className="size-2 rounded-full bg-hue-solid"
                    />
                    {called(t.id) || firstUp(t.names[0])}
                    <span className="text-muted tabular-nums">{Math.round((t.articles / world.articles) * 100)}%</span>
                  </button>
                </li>
              ))}
            </ul>
          </div>
        )}
        {facts.length > 0 && <p className="text-body text-default">{facts.join(' ')}</p>}
      </div>
      {world.like.length > 0 && (
        <Section title={w.worlds.like}>
          <ul className="row-list max-lg:mx-2">
            {world.like.map((l) => {
              const both = world.same.find((s) => s.id === l.id)
              return (
                <li key={l.id}>
                  <Row
                    title={l.name}
                    say={
                      both
                        ? w.worlds.shared(both.articles, world.recent)
                        : l.themes.map(called).filter(Boolean).join(', ') || w.worlds.near
                    }
                    onClick={() => onWorld(l.id)}
                  />
                </li>
              )
            })}
          </ul>
        </Section>
      )}
      {stars.length > 0 && (
        <Section title={words.itsArticles}>
          <div className={`${strip} px-5 pb-2 lg:px-2`}>
            {unread.length > 0 && (
              <Button className="max-lg:min-h-11" onClick={() => void onChange(unread, { do: 'read' })}>
                <Icon name="check" />
                {w.markRead(unread.length)}
              </Button>
            )}
            <Button className="max-lg:min-h-11" onClick={onList}>
              <Icon name="library" />
              {w.openList}
            </Button>
          </div>
          <Stars key={world.id} {...shared} stars={stars} first={world.like.length > 0 ? 8 : LISTED} />
        </Section>
      )}
    </>
  )
}
