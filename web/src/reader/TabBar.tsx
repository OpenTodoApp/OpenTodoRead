import type { Words } from '../i18n/words'
import { feel } from '../appShell'
import { Icon, type IconName } from '../ui'

export type Tab = 'today' | 'all' | 'memory' | 'sources'

const tabs: { id: Tab; icon: IconName; label: (w: Words) => string }[] = [
  { id: 'today', icon: 'sparkles', label: (w) => w.tabToday },
  { id: 'all', icon: 'newspaper', label: (w) => w.everything },
  { id: 'memory', icon: 'library', label: (w) => w.memory },
  { id: 'sources', icon: 'rss', label: (w) => w.sources },
]

/** The room the bar keeps under the content on a phone: its height, the gap under it and the safe area. */
export const tabBarRoom = 'max-lg:pb-[calc(6.5rem+var(--player-room,0px)+env(safe-area-inset-bottom))]'

/** The phone's places (proposal A, "Come OpenTodo", as OpenTodo's TabBar): a floating bar at the bottom with Today,
 * Everything, Memory and Sources as icons (their names are read out, not shown: pixari found the words too many for the
 * room), the current one marked in the accent on a raised pill, and beside it a round button
 * that asks or searches. A dot on Everything says there is something unread beyond the five. The content fades under
 * the bar so no text shows through it. Only below 1024 px; on a computer the sidebar holds the same places. */
export function TabBar({
  words,
  current,
  dot,
  page = false,
  onTab,
  onAsk,
}: {
  words: Words
  current: Tab | null
  /** Something unread beyond the five. */
  dot?: boolean
  /** Over a page to read, which is on the surface and not on the ground. */
  page?: boolean
  onTab: (tab: Tab) => void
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
          {tabs.map((t) => {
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
                <span className="relative flex">
                  <Icon name={t.icon} size="md" />
                  {t.id === 'all' && dot && !on && (
                    <span aria-hidden="true" className="absolute -end-1 -top-0.5 size-1.5 rounded-full bg-accent" />
                  )}
                </span>
                <span className="sr-only">{t.label(words)}</span>
              </button>
            )
          })}
        </nav>
        <button
          type="button"
          aria-label={words.askOrSearch}

          onClick={onAsk}
          className="pointer-events-auto grid size-14 shrink-0 cursor-pointer place-items-center rounded-full bg-accent text-on-accent shadow-3 [-webkit-tap-highlight-color:transparent] active:scale-95"
        >
          <Icon name="search" size="md" />
        </button>
      </div>
    </div>
  )
}
