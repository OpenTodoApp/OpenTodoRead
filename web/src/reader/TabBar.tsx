import type { Words } from '../i18n/words'
import { feel } from '../appShell'
import { Icon, type IconName } from '../ui'
import type { Home } from './Sidebar'

const tabs: { id: Home; icon: IconName; label: (w: Words) => string }[] = [
  { id: 'today', icon: 'sparkles', label: (w) => w.tabToday },
  { id: 'podcasts', icon: 'headphones', label: (w) => w.podcasts },
  { id: 'library', icon: 'library', label: (w) => w.library.title },
  { id: 'explore', icon: 'compass', label: (w) => w.explore },
]
const everyUnread: (typeof tabs)[number] = { id: 'today', icon: 'inbox', label: (w) => w.unread }

/** The room the bar keeps under the content on a phone: its height, the gap under it and the safe area. */
export const tabBarRoom = 'max-lg:pb-[calc(6.5rem+var(--player-room,0px)+env(safe-area-inset-bottom))]'

/** The phone's places (proposal A, "Come OpenTodo", as OpenTodo's TabBar): a floating bar at the bottom with Today,
 * the podcasts, the library and Explore as icons (their names are read out, not shown: pixari found the words too many for the
 * room), the current one marked in the accent on a raised pill, and beside it a round button
 * that searches the library. The rest is in the drawer. The content fades under
 * the bar so no text shows through it. Only below 1024 px; on a computer the sidebar holds the same places. */
export function TabBar({
  words,
  current,
  page = false,
  byDate = false,
  onTab,
  onAsk,
}: {
  words: Words
  current?: Home
  /** Over a page to read, which is on the surface and not on the ground. */
  page?: boolean
  /** Whether the first place is every unread article and not the five of today. */
  byDate?: boolean
  onTab: (tab: Home) => void
  onAsk: () => void
}) {
  return (
    <div data-phone-bar className="pointer-events-none fixed inset-x-0 bottom-0 z-bar lg:hidden">
      <div
        aria-hidden="true"
        className={`absolute inset-x-0 bottom-0 h-[calc(7rem+env(safe-area-inset-bottom))] bg-linear-to-t to-transparent ${page ? 'from-surface via-surface/80' : 'from-ground via-ground/80'}`}
      />
      <div className="relative mx-auto flex max-w-[30rem] items-center gap-3 px-4 pb-[calc(1rem+env(safe-area-inset-bottom))]">
        <nav
          aria-label={words.places}
          className="pointer-events-auto flex flex-1 items-center rounded-full border border-soft bg-pop p-1 shadow-3"
        >
          {(byDate ? [everyUnread, ...tabs.slice(1)] : tabs).map((t) => {
            const on = current === t.id
            return (
              <button
                key={t.id}
                type="button"
                data-tab={t.id}
                aria-current={on ? 'page' : undefined}
                onClick={() => {
                  if (!on) feel('selection')
                  onTab(t.id)
                }}
                data-tip={t.label(words)}
                className={`relative flex h-12 min-w-0 flex-1 cursor-pointer flex-col items-center justify-center rounded-full select-none [-webkit-touch-callout:none] [-webkit-tap-highlight-color:transparent] ${
                  on ? 'bg-raised text-accent shadow-2' : 'text-muted'
                }`}
              >
                <Icon name={t.icon} size="md" />
                <span className="sr-only">{t.label(words)}</span>
              </button>
            )
          })}
        </nav>
        <button
          type="button"
          aria-label={words.library.find}

          onClick={onAsk}
          className="pointer-events-auto grid size-14 shrink-0 cursor-pointer place-items-center rounded-full bg-accent text-on-accent shadow-3 [-webkit-tap-highlight-color:transparent] active:scale-95"
        >
          <Icon name="search" size="md" />
        </button>
      </div>
    </div>
  )
}
