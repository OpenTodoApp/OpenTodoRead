import { useState } from 'react'
import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { useQueueActions } from '../player/useQueueActions'
import { useLayOn } from '../tables/laying'
import { Icon, type IconName } from '../ui'
import { CollectMenu, LaterMenu } from './DecideMenus'
import { actsOn, keptMenuOf } from './EntryBar'
import { KeptMenu } from './KeptMenu'
import { putOff } from './place'
import { Dialog } from './Dialog'
import type { Decide } from './ItemRow'
import { ReasonList } from './ReasonList'
import type { Reason } from './reasons'
import { VersionList } from './VersionList'

/** What a card has no room for: every reason the article is here, and its actions by name. On a phone it comes from the
 * bottom, where the thumb is. A decision closes it, but for the collections, which may be more
 * than one. */
export function CardSheet({
  item,
  words,
  lang,
  reasons,
  decide,
  onCorrect,
  start,
  onVersion,
  onClose,
}: {
  item: Item
  words: Words
  lang: string
  reasons: Reason[]
  decide?: Decide
  onCorrect?: (item: Item, more: boolean) => void
  /** It opens at the times to put it off to. */
  start?: 'later'
  /** Opens another article on the same news. */
  onVersion?: (id: number) => void
  onClose: () => void
}) {
  const [menu, setMenu] = useState<'later' | 'collect' | 'kept' | null>(start ?? null)
  const layOn = useLayOn()
  const after = (run: () => void) => () => {
    onClose()
    run()
  }
  // With a pointer the bar is right beside the menu, and each of its buttons says its name.
  const [barBeside] = useState(() => !!globalThis.matchMedia?.('(min-width: 1024px) and (pointer: fine)').matches)
  const lining = useQueueActions(words, item)
  const actions: { icon: IconName; label: string; run: () => void; on?: boolean }[] = [
    ...(decide
      ? [
          ...actsOn(item, words, decide)
            .filter((a) => !a.off && !barBeside)
            .map((a) => ({
              ...a,
              run:
                a.id === 'later'
                  ? () => setMenu('later')
                  : a.id === 'keep' && a.on && decide.memory
                    ? () => setMenu('kept')
                    : after(a.run),
            })),
          { icon: 'layers' as const, label: words.toCollection, run: () => setMenu('collect') },
          ...(layOn
            ? [
                {
                  icon: 'lamp-desk' as const,
                  label: words.tables.lay,
                  run: after(() => layOn({ what: { items: [item.id] } })),
                },
              ]
            : []),
          ...(decide.onSelect
            ? [{ icon: 'square-check' as const, label: words.many.select, run: after(() => decide.onSelect!(item)) }]
            : []),
        ]
      : []),
    ...lining.map((a) => ({ ...a, run: after(a.run) })),
    ...(onCorrect
      ? [
          {
            icon: 'thumbs-up' as const,
            label: words.moreLikeThis,
            on: item.said === true,
            run: after(() => onCorrect(item, true)),
          },
          {
            icon: 'thumbs-down' as const,
            label: words.lessLikeThis,
            on: item.said === false,
            run: after(() => onCorrect(item, false)),
          },
        ]
      : []),
  ]
  if (menu === 'kept' && item.kept && decide?.memory)
    return <KeptMenu {...keptMenuOf(item, decide.memory)} words={words} wide={false} onClose={onClose} />
  return (
    <Dialog title={item.title} words={words} onClose={onClose} menu>
      {!menu && reasons.length > 0 && <ReasonList reasons={reasons} />}
      {!menu && item.versions && onVersion && (
        <VersionList item={item} words={words} lang={lang} onOpen={(id) => after(() => onVersion(id))()} />
      )}
      {actions.length > 0 && (
        <div className={`-mx-2 ${!menu && reasons.length > 0 ? 'border-t border-soft pt-2' : ''}`}>
          {decide && menu === 'later' ? (
            <LaterMenu
              words={words}
              lang={lang}
              off={putOff(item)}
              onPick={(until) => after(() => decide.onLater(item, until))()}
            />
          ) : decide && menu === 'collect' ? (
            <CollectMenu
              words={words}
              collections={decide.collections}
              chosen={item.labels}
              about={{ ids: [item.id] }}
              onChoose={(c, on) => decide.onCollect(item, c, on)}
              onClose={onClose}
            />
          ) : (
            <ul>
              {actions.map((a) => (
                <li key={a.label}>
                  <button
                    type="button"
                    aria-pressed={a.on}
                    onClick={a.run}
                    className="flex min-h-9 w-full cursor-pointer items-center gap-3 rounded-control px-2 text-left max-lg:min-h-11 pointer-coarse:min-h-11 text-body text-default hover:bg-hover"
                  >
                    <Icon
                      name={a.icon}
                      size="sm"
                      className={
                        a.on
                          ? `text-accent ${a.icon === 'bookmark' || a.icon.startsWith('thumbs') ? 'fill-current' : ''}`
                          : 'text-muted'
                      }
                    />
                    {a.label}
                  </button>
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
    </Dialog>
  )
}
