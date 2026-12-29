import { useState } from 'react'
import type { Item } from '../api'
import type { Words } from '../i18n/words'
import { useQueueActions } from '../player/useQueueActions'
import { Icon, type IconName } from '../ui'
import { CollectMenu, LaterMenu } from './DecideMenus'
import { isEpisode } from './episodes'
import { putOff } from './place'
import { Dialog } from './Dialog'
import type { Decide } from './ItemRow'
import { ReasonList } from './ReasonList'
import type { Reason } from './reasons'
import { VersionList } from './Versions'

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
  onVersion,
  onClose,
}: {
  item: Item
  words: Words
  lang: string
  reasons: Reason[]
  decide?: Decide
  onCorrect?: (item: Item, more: boolean) => void
  /** Opens another article on the same news. */
  onVersion?: (id: number) => void
  onClose: () => void
}) {
  const [menu, setMenu] = useState<'later' | 'collect' | null>(null)
  const after = (run: () => void) => () => {
    onClose()
    run()
  }
  const lining = useQueueActions(words, item)
  const actions: { icon: IconName; label: string; run: () => void; on?: boolean }[] = [
    ...(decide
      ? [
          { icon: 'clock' as const, label: words.readLater, run: () => setMenu('later') },
          { icon: 'layers' as const, label: words.toCollection, run: () => setMenu('collect') },
        ]
      : []),
    // An episode begun is heard, or goes on: only what was not touched is skipped.
    ...(decide && !item.read && !item.position
      ? [{ icon: 'x' as const, label: words.skip, run: after(() => decide.onSkip(item)) }]
      : []),
    ...(decide?.onHeard && isEpisode(item)
      ? [
          {
            icon: item.read ? ('circle' as const) : ('check' as const),
            label: item.read ? words.markUnheard : words.markHeard,
            run: after(() => decide.onHeard?.(item)),
          },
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
  return (
    <Dialog title={item.title} words={words} onClose={onClose} sheet>
      {reasons.length > 0 && <ReasonList reasons={reasons} />}
      {item.versions && onVersion && (
        <VersionList item={item} words={words} lang={lang} onOpen={(id) => after(() => onVersion(id))()} />
      )}
      {item.why && onCorrect && (
        <p className="text-meta text-muted">
          {words.thumbLess(item.source)} {words.thumbMore(item.source)}
        </p>
      )}
      {actions.length > 0 && (
        <div className="-mx-2 border-t border-soft pt-2">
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
                    className="flex min-h-11 w-full cursor-pointer items-center gap-3 rounded-control px-2 text-left text-body text-default hover:bg-hover"
                  >
                    <Icon name={a.icon} size="sm" className={a.on ? 'fill-current text-accent' : 'text-muted'} />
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
