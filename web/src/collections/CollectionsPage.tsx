import { useState, type PointerEvent } from 'react'
import type { LabelCount, LabelCover } from '../api'
import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { small } from '../podcasts/Cover'
import { below, levels } from '../reader/collections'
import { startDrag } from '../reader/drag'
import { ListMenu, type ListAct } from '../reader/ListMenu'
import { MenuButton } from '../reader/MenuButton'
import { Button, Icon } from '../ui'
import { Dot } from './Dot'
import { useCollectionHue } from './hues'

/** From how many on the page has a field to find one. */
const MANY = 12

/** Every collection, each with what is in it on its cover, in the person's order. Those inside another are named under
 * it, and are on its page. With a mouse one is dragged between two to put it there, or onto another to put it inside. */
export function CollectionsPage({
  words,
  labels,
  covers,
  acts,
  onOpen,
  onNew,
  onTidy,
  onOrder,
  onNest,
  onMenu,
}: {
  words: Words
  labels: LabelCount[]
  covers: Record<string, LabelCover>
  acts: (label: string) => ListAct[]
  onOpen: (label: string) => void
  onNew: () => void
  /** Goes to what was never filed. */
  onTidy: () => void
  onOrder: (label: string, beside: string, after: boolean) => void
  onNest: (label: string, inside: string) => void
  onMenu: () => void
}) {
  const w = words.shape
  const [find, setFind] = useState('')
  const [held, setHeld] = useState('')
  const names = labels.map((l) => l.label)
  const looked = find.trim().toLocaleLowerCase()
  const shown = looked ? names.filter((n) => levels(n).toLocaleLowerCase().includes(looked)) : below(names)
  const drag = (label: string) => (e: PointerEvent<HTMLElement>) =>
    startDrag(e, levels(label), {
      onLift: () => setHeld(label),
      onEnd: () => setHeld(''),
      onDrop: (target) => {
        const at = target.indexOf(':')
        const [where, other] = [target.slice(0, at), target.slice(at + 1)]
        if (where === 'into') onNest(label, other)
        else onOrder(label, other, where === 'after')
      },
    })
  return (
    <main
      aria-label={words.labels}
      className="min-w-0 flex-1 bg-surface lg:min-h-0 lg:overflow-y-auto"
      data-drop-scroll
    >
      <div className="page pb-16">
        <header className="flex flex-wrap items-center gap-x-1 gap-y-4">
          <div className="flex min-w-0 flex-1 items-center gap-1">
            <h1 className="page-title">{words.labels}</h1>
            <HelpLink words={words} page="collections" topic={words.labels} className="me-auto" />
            <Button variant="ghost" className="max-lg:hidden" onClick={onTidy}>
              <Icon name="inbox" /> {words.loose.title}
            </Button>
            <Button
              variant="ghost"
              className="max-lg:size-11 max-lg:p-0 lg:-me-3"
              aria-label={words.newLabel}
              onClick={onNew}
            >
              <Icon name="plus" />
              <span className="max-lg:hidden">{words.newLabel}</span>
            </Button>
            <MenuButton words={words} onMenu={onMenu} />
          </div>
          <div className="-mt-2 w-full lg:hidden">
            <Button variant="ghost" className="-ms-3 min-h-11" onClick={onTidy}>
              <Icon name="inbox" /> {words.loose.title}
            </Button>
          </div>
          {names.length > MANY && (
            <label className="search-box w-full">
              <Icon name="search" className="shrink-0 text-faint" />
              <input
                type="search"
                value={find}
                onChange={(e) => setFind(e.target.value)}
                placeholder={w.find}
                aria-label={w.find}
                className="min-w-0 flex-1 bg-transparent outline-none placeholder:text-muted"
              />
            </label>
          )}
        </header>
        {names.length === 0 && (
          <div className="mt-12 max-w-md">
            <p className="part-title">{w.none}</p>
            <p className="mt-2 text-body text-muted">{w.noneBody}</p>
          </div>
        )}
        {looked && shown.length === 0 && <p className="mt-12 part-title">{words.noResults}</p>}
        <ul className="mt-8 grid grid-cols-2 gap-x-4 gap-y-5 sm:grid-cols-3 lg:grid-cols-4 lg:gap-x-6 lg:gap-y-9">
          {shown.map((name) => {
            const l = labels.find((x) => x.label === name)!
            return (
              <Card
                key={name}
                words={words}
                of={l}
                cover={covers[name]}
                inside={below(names, name).map((n) => n.slice(name.length + 1))}
                acts={acts(name)}
                zones={!!held && held !== name && !looked}
                onOpen={() => onOpen(name)}
                onPointerDown={looked ? undefined : drag(name)}
              />
            )
          })}
        </ul>
      </div>
    </main>
  )
}

const zone =
  'absolute inset-y-0 z-raised w-[calc(25%+0.75rem)] before:absolute before:inset-y-0 before:w-0.5 before:rounded-full data-drop-over:before:bg-accent'

function Card({
  words,
  of,
  cover,
  inside,
  acts,
  zones,
  onOpen,
  onPointerDown,
}: {
  words: Words
  of: LabelCount
  cover?: LabelCover
  /** The names of those right inside it. */
  inside: string[]
  acts: ListAct[]
  /** Another is being dragged: where it can be let go. */
  zones: boolean
  onOpen: () => void
  onPointerDown?: (e: PointerEvent<HTMLElement>) => void
}) {
  const name = levels(of.label)
  return (
    <li className="group/card relative min-w-0 select-none data-dragging:opacity-40" onPointerDown={onPointerDown}>
      <Art of={of.label} cover={cover} />
      <div className="mt-2 flex items-start gap-1">
        <div className="min-w-0 flex-1 pt-1">
          <button
            type="button"
            onClick={onOpen}
            className="flex w-full cursor-pointer items-center gap-2 text-start text-body font-medium text-strong outline-none after:absolute after:inset-0 after:rounded-card focus-visible:after:outline-2 focus-visible:after:outline-offset-4 focus-visible:after:outline-focus"
          >
            <Dot of={of.label} />
            <span className="truncate">{name}</span>
            {of.temporary && (
              <span role="img" aria-label={words.temporaryLabel} data-tip={words.temporaryLabel} className="text-muted">
                <Icon name="sparkles" size="xs" />
              </span>
            )}
            {of.shared && (
              <span role="img" aria-label={words.sharedFeed} className="text-muted">
                <Icon name="share-2" size="xs" />
              </span>
            )}
          </button>
          {inside.length > 0 && <p className="mt-0.5 truncate text-meta text-muted">{inside.map(levels).join(', ')}</p>}
        </div>
        <span className="relative z-raised -me-2 max-lg:-my-2 max-lg:-me-3">
          <ListMenu words={words} title={name} label={words.shape.optionsOf(name)} acts={acts} />
        </span>
      </div>
      {zones && (
        <>
          <span
            data-drop={`into:${of.label}`}
            className="absolute inset-0 z-raised rounded-card data-drop-over:bg-accent/15 data-drop-over:ring-2 data-drop-over:ring-accent"
          />
          <span data-drop={`before:${of.label}`} className={`${zone} -start-3 before:start-0`} />
          <span data-drop={`after:${of.label}`} className={`${zone} -end-3 before:end-0`} />
        </>
      )}
    </li>
  )
}

/** The least a picture has to be across to be worth a cover: smaller ones are marks and icons. */
const SMALL = 240

/** The cover, in the colour of the collection: the last pictures in it, or its last titles. */
function Art({ of, cover }: { of: string; cover?: LabelCover }) {
  const hueOf = useCollectionHue()
  // Those that do not come, and those too small to fill their place.
  const [unfit, setUnfit] = useState<string[]>([])
  const pictures = cover?.pictures.filter((p) => !unfit.includes(p)) ?? []
  const leave = (p: string) => setUnfit((m) => [...m, p])
  const box =
    'aspect-[4/3] w-full overflow-hidden rounded-card bg-hue-soft transition-shadow duration-(--duration-ui) group-hover/card:shadow-2'
  if (pictures.length > 0)
    return (
      <div
        data-hue={hueOf(of)}
        className={`${box} grid gap-1 p-1.5 ${pictures.length === 1 ? '' : pictures.length === 2 ? 'grid-cols-2' : 'grid-cols-3 grid-rows-2'}`}
      >
        {pictures.map((p, i) => (
          <img
            key={p}
            src={small(p)}
            alt=""
            draggable={false}
            loading="lazy"
            decoding="async"
            onLoad={(e) => e.currentTarget.naturalWidth < SMALL && leave(p)}
            onError={() => leave(p)}
            className={`size-full min-h-0 min-w-0 rounded-picture object-cover ${pictures.length > 2 && i === 0 ? 'col-span-2 row-span-2' : ''}`}
          />
        ))}
      </div>
    )
  const titles = cover?.titles ?? []
  return (
    <div
      aria-hidden="true"
      data-hue={hueOf(of)}
      className={`${box} flex flex-col gap-1.5 p-3.5 font-serif text-strong lg:p-4`}
    >
      {titles.map((t, i) => (
        <p key={t} className={i === 0 ? 'line-clamp-3 text-[1.0625rem] leading-snug' : 'line-clamp-1 text-meta'}>
          {t}
        </p>
      ))}
      {cover && titles.length === 0 && <Icon name="tag" className="m-auto text-hue" />}
    </div>
  )
}
