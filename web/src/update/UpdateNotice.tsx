import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import { useNewer } from './useNewer'

/** Says that the server has a newer version than this page, as OpenTodo's UpdateBanner. */
export function UpdateNotice({ words }: { words: Words }) {
  const [newer, dismiss] = useNewer()
  return <UpdateNoticeView words={words} shown={!!newer} onReload={() => location.reload()} onClose={dismiss} />
}

/** It floats at the foot of the window, so nothing moves under the person's finger, and steps aside while something
 * marked data-holds-notice is there: an undo, what was just kept, or changes not saved yet, which a reload would lose.
 * On a phone it also waits for the article (data-reading) to be closed: there it would cover the text. */
export function UpdateNoticeView({
  words,
  shown,
  onReload,
  onClose,
}: {
  words: Words
  shown: boolean
  onReload: () => void
  onClose: () => void
}) {
  return (
    <div role="status" className="group-has-data-holds-notice/app:hidden group-has-data-reading/app:max-lg:hidden">
      {shown && (
        <div className="fixed inset-x-4 bottom-[calc(1rem+var(--player-room,0px)+env(safe-area-inset-bottom))] z-overlay mx-auto flex max-w-sm items-center gap-1 rounded-control border border-default bg-pop py-1.5 ps-3 pe-1.5 text-body shadow-2 group-has-data-phone-bar/app:max-lg:bottom-[calc(6.5rem+var(--player-room,0px)+env(safe-area-inset-bottom))] lg:inset-x-auto lg:right-6 lg:bottom-[calc(1.5rem+var(--player-room,0px))]">
          <p className="min-w-0 flex-1 pe-2">{words.newVersion}</p>
          <Button variant="ghost" size="sm" className="text-accent max-lg:min-h-11" onClick={onReload}>
            {words.reload}
          </Button>
          <Button
            variant="ghost"
            size="sm"
            className="ui-btn--icon max-lg:min-h-11 max-lg:min-w-11"
            aria-label={words.close}
            onClick={onClose}
          >
            <Icon name="x" />
          </Button>
        </div>
      )}
    </div>
  )
}
