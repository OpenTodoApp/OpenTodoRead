import { useState } from 'react'
import type { Front, Item } from '../api'
import type { Words } from '../i18n/words'
import type { Decide } from '../reader/ItemRow'
import { ListMenu } from '../reader/ListMenu'
import { MenuButton } from '../reader/MenuButton'
import { Picked } from '../reader/Picked'
import { Piece } from '../reader/Piece'
import { putOff } from '../reader/place'
import { stateOf, waits } from '../reader/state'
import { Button, Problem } from '../ui'
import type { useFront } from './useFront'

const act = 'rounded-full px-4 max-lg:min-h-11'

/** A page like Today that the person made for a theme: its name, a few articles chosen for the day, and then it is over. */
export function FrontPageView({
  front,
  got: { page, problem, busy, more },
  words,
  lang,
  now,
  decide,
  onOpen,
  onVersion,
  onListen,
  onCorrect,
  onEdit,
  onRemove,
  onFind,
  onMenu,
}: {
  front: Front
  got: Pick<ReturnType<typeof useFront>, 'page' | 'problem' | 'busy' | 'more'>
  words: Words
  lang: string
  now?: number
  decide: (item: Item) => Decide
  onOpen: (item: Item) => void
  onVersion?: (id: number) => void
  onListen: (item: Item) => (() => void) | undefined
  onCorrect: (item: Item, more: boolean) => void
  onEdit: () => void
  onRemove: () => void
  /** Looks on the web for sites that write about it; absent when it is about nothing in words, or on the demo. */
  onFind?: () => void
  /** Opens the sidebar on a phone. */
  onMenu: () => void
}) {
  const [opened] = useState(() => Date.now())
  const w = words.fronts
  const picks = (page?.picks ?? []).filter((p) => !putOff(p) && stateOf(p) !== 'skipped')
  const large = picks.find(waits)
  const others = picks.filter((p) => p !== large && !p.read)
  const done = picks.filter((p) => p !== large && p.read)
  const over = !large && others.length === 0
  const empty = over && done.length === 0
  const piece = (it: Item, big = false) => (
    <Piece
      key={it.id}
      large={big}
      item={it}
      words={words}
      lang={lang}
      decide={decide(it)}
      onOpen={onOpen}
      onVersion={onVersion}
      onListen={onListen(it)}
      onCorrect={onCorrect}
    />
  )
  const next = page && (
    <div className="flex flex-wrap gap-2">
      {page.more && (
        <Button variant={over ? 'primary' : 'secondary'} className={act} disabled={busy} onClick={() => void more()}>
          {words.nextFive}
        </Button>
      )}
      {empty && !page.more && (
        <Button className={act} onClick={onFind ?? onEdit}>
          {onFind ? words.find.field : w.edit}
        </Button>
      )}
    </div>
  )
  return (
    <main aria-label={front.name} className="min-w-0 flex-1 bg-surface lg:min-h-0 lg:overflow-y-auto">
      <div className="page pb-10 lg:pb-16">
        <header>
          <div className="flex items-center gap-1">
            <p className="me-auto text-body text-muted first-letter:uppercase">
              {new Date(now ?? opened).toLocaleDateString(lang, { weekday: 'long', day: 'numeric', month: 'long' })}
            </p>
            <ListMenu
              words={words}
              title={front.name}
              acts={[
                { icon: 'pencil', label: w.edit, run: onEdit },
                ...(onFind ? [{ icon: 'search' as const, label: words.find.field, run: onFind }] : []),
                { icon: 'trash-2', label: words.remove, run: onRemove },
              ]}
            />
            <MenuButton words={words} onMenu={onMenu} />
          </div>
          <h1 className="page-title mt-1 break-words">{front.name}</h1>
        </header>
        <Problem>{problem}</Problem>
        {page?.note && !problem && (
          <p role="status" className="mt-3 max-w-[60ch] text-meta text-muted">
            {page.note}
          </p>
        )}
        {page ? (
          <>
            {over && (
              <p className="mt-8 font-serif text-[1.375rem] leading-tight text-strong">
                {empty ? w.nothing : words.thatsAll}
              </p>
            )}
            <Picked
              words={words}
              lang={lang}
              now={now}
              large={large}
              others={others}
              othersLabel={w.others(front.name)}
              done={done}
              over={over}
              piece={piece}
              decide={decide}
              onOpen={onOpen}
              next={next}
            />
          </>
        ) : (
          busy && (
            <p role="status" className="mt-8 text-body text-muted">
              {w.choosing}
            </p>
          )
        )}
      </div>
    </main>
  )
}
