import type { Words } from '../i18n/words'
import { Icon, type IconName } from '../ui'
import { Dialog } from './Dialog'

/** What a phone shared to Read (the manifest's share target opens /share?title=&text=&url=). */
export type Shared = { title: string; url: string }

/** Reads a share from the address, if the page opened as one: the link may come as url, or inside text. */
export function sharedFrom(path: string, search: string): Shared | null {
  if (path !== '/share') return null
  const q = new URLSearchParams(search)
  const text = q.get('text') ?? ''
  const url = q.get('url') || /https?:\/\/\S+/.exec(text)?.[0] || ''
  const title = (q.get('title') || text.replace(url, '')).trim().slice(0, 200)
  if (!/^https?:\/\//.test(url) && !title) return null
  return { title, url: /^https?:\/\//.test(url) ? url : '' }
}

/** A page shared to Read from any app on the phone (proposal A, "Dal telefono"): what it is, then what Read can do
 * with it, each with a line that says what happens. */
export function ShareSheet({
  words,
  shared,
  onFollow,
  onKnow,
  onSearch,
  onClose,
}: {
  words: Words
  shared: Shared
  onFollow: () => void
  onKnow: () => void
  onSearch: () => void
  onClose: () => void
}) {
  const site = shared.url ? new URL(shared.url).hostname.replace(/^www\./, '') : ''
  const subject = shared.title || site
  const choices: { icon: IconName; title: string; line: string; run: () => void; show: boolean }[] = [
    { icon: 'rss', title: words.shareFollow(site), line: words.shareFollowLine, run: onFollow, show: !!site },
    { icon: 'library', title: words.shareKnow, line: words.shareKnowLine, run: onKnow, show: !!subject },
    { icon: 'search', title: words.shareSearch, line: words.shareSearchLine, run: onSearch, show: !!subject },
  ]
  return (
    <Dialog title={words.shareTitle} words={words} onClose={onClose}>
      <div className="flex flex-col gap-1 rounded-card bg-sunken p-4">
        {site && <span className="text-meta text-muted">{site}</span>}
        {shared.title && <p className="font-serif text-[1.25rem] leading-[1.25] text-strong">{shared.title}</p>}
      </div>
      <ul className="flex flex-col gap-2">
        {choices
          .filter((c) => c.show)
          .map((c) => (
            <li key={c.icon}>
              <button
                type="button"
                onClick={c.run}
                className="flex w-full cursor-pointer items-center gap-3 rounded-surface border border-soft bg-surface p-3 text-left hover:bg-hover"
              >
                <span className="grid size-10 shrink-0 place-items-center rounded-full bg-accent-soft text-accent">
                  <Icon name={c.icon} />
                </span>
                <span className="flex min-w-0 flex-col">
                  <span className="text-body font-medium text-strong">{c.title}</span>
                  <span className="text-meta text-muted">{c.line}</span>
                </span>
              </button>
            </li>
          ))}
      </ul>
    </Dialog>
  )
}
