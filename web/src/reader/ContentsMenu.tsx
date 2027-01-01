import { useLayoutEffect, useRef, useState, type RefObject } from 'react'
import { flushSync } from 'react-dom'
import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'
import { chapterNow, goToChapter, type Chapter } from './contents'
import { Popover } from './DecideMenus'
import { Dialog } from './Dialog'

/** The button above a long text for its chapters: a menu under the bar on a computer, a sheet on a phone. */
export function ContentsMenu({
  words,
  chapters,
  text,
  onPick,
}: {
  words: Words
  chapters: Chapter[]
  /** What holds the text. */
  text: RefObject<HTMLElement | null>
  /** Before it goes there. */
  onPick?: () => void
}) {
  const box = useRef<HTMLDivElement>(null)
  const [open, setOpen] = useState<{ now: number; wide: boolean }>()
  function close() {
    setOpen(undefined)
    box.current?.querySelector('button')?.focus()
  }
  function show() {
    const wide = window.matchMedia?.('(min-width: 1024px)').matches ?? true
    setOpen({ now: chapterNow(text.current, chapters), wide })
  }
  function pick(c: Chapter) {
    onPick?.()
    // Nothing behind an open sheet takes the focus.
    flushSync(() => setOpen(undefined))
    goToChapter(text.current, c)
  }
  const list = open && <Chapters words={words} chapters={chapters} now={open.now} onPick={pick} />
  return (
    <div ref={box}>
      <Button
        variant="ghost"
        size="sm"
        className={`ui-btn--icon ${open ? 'bg-selected text-strong' : ''}`}
        aria-label={words.contents}
        data-tip={words.contents}
        aria-expanded={!!open}
        onClick={() => (open ? close() : show())}
      >
        <Icon name="list" />
      </Button>
      {open?.wide && (
        <Popover className="me-3 w-88" onClose={close}>
          {list}
        </Popover>
      )}
      {open && !open.wide && (
        <Dialog title={words.contents} words={words} onClose={close} sheet>
          <div className="-mx-2 -mt-2">{list}</div>
        </Dialog>
      )}
    </div>
  )
}

/** The chapters by name, with the minutes each takes; the one being read is marked, and in view. */
function Chapters({
  words,
  chapters,
  now,
  onPick,
}: {
  words: Words
  chapters: Chapter[]
  now: number
  onPick: (c: Chapter) => void
}) {
  const nav = useRef<HTMLElement>(null)
  const first = Math.max(0, now)
  useLayoutEffect(() => {
    const row = nav.current!.querySelectorAll('button')[first]
    nav.current!.scrollTop = row.offsetTop - nav.current!.clientHeight / 2
    row.focus({ preventScroll: true })
  }, [first])
  return (
    <nav ref={nav} aria-label={words.contents} className="relative lg:max-h-[70dvh] lg:overflow-y-auto">
      <ul>
        {chapters.map((c, i) => (
          <li key={i}>
            <button
              type="button"
              data-focus={i === first ? '' : undefined}
              aria-current={i === now ? 'location' : undefined}
              onClick={() => onPick(c)}
              style={{ paddingInlineStart: `${0.5 + c.depth}rem` }}
              className={`flex min-h-9 w-full cursor-pointer items-baseline gap-3 rounded-control py-2 pe-2 text-left text-body hover:bg-hover focus-visible:-outline-offset-2 max-lg:min-h-12 max-lg:py-3 ${
                i === now
                  ? 'bg-selected font-medium text-strong'
                  : (chapters[i + 1]?.depth ?? 0) > c.depth
                    ? 'font-medium text-strong'
                    : 'text-default'
              }`}
            >
              <span className="min-w-0 flex-1 wrap-anywhere">{c.name}</span>
              {c.minutes && (
                <span className="shrink-0 text-meta font-normal text-muted tabular-nums">
                  {words.minutes(c.minutes)}
                </span>
              )}
            </button>
          </li>
        ))}
      </ul>
    </nav>
  )
}
