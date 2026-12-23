import { useState } from 'react'
import type { Words } from '../i18n/words'
import { Button, Icon, SegmentedControl } from '../ui'
import { Popover } from './DecideMenus'
import { setTextLook, TEXT_SIZES, TEXT_WIDTHS, textScale, useTextLook, type TextLook, type TextWidth } from './textLook'

/** The button above an article for its text's size and width. The menu hangs from the bar the button is in, so that it
 * stays on a phone's screen. */
export function TextLookMenu({ words, onWidth }: { words: Words; onWidth?: () => void }) {
  const look = useTextLook()
  const [open, setOpen] = useState(false)
  return (
    // Away from the button beside it, which leaves the app.
    <div className="pointer-coarse:ms-2">
      <Button
        variant="ghost"
        size="sm"
        className={`ui-btn--icon ${open ? 'bg-selected text-strong' : ''}`}
        aria-label={words.textLook}
        title={words.textLook}
        aria-expanded={open}
        onClick={() => setOpen(!open)}
      >
        <Icon name="a-large-small" />
      </Button>
      {open && (
        <Popover className="me-3 w-64" onClose={() => setOpen(false)}>
          <TextLookPanel
            words={words}
            look={look}
            onChange={(change) => {
              setTextLook(change)
              if (change.width) onWidth?.()
            }}
          />
        </Popover>
      )}
    </div>
  )
}

export function TextLookPanel({
  words,
  look,
  onChange,
}: {
  words: Words
  look: TextLook
  onChange: (change: Partial<TextLook>) => void
}) {
  const at = TEXT_SIZES.indexOf(look.size)
  const step = (by: number, label: string, glyph: string) => (
    <Button
      size="sm"
      className="h-9 flex-1 font-serif aria-disabled:cursor-default aria-disabled:opacity-40 max-lg:h-11"
      aria-label={label}
      title={label}
      // Not disabled at the ends, so that the keyboard's focus stays on it.
      aria-disabled={!TEXT_SIZES[at + by]}
      onClick={() => TEXT_SIZES[at + by] && onChange({ size: TEXT_SIZES[at + by] })}
    >
      <span className={`${glyph} leading-none`}>A</span>
    </Button>
  )
  return (
    <div role="group" aria-label={words.textLook} className="flex flex-col gap-2 p-2">
      <div className="flex items-center gap-2">
        {step(-1, words.textSmaller, 'text-body')}
        <span role="status" className="w-14 text-center text-meta text-default tabular-nums">
          {Math.round(textScale[look.size] * 100)}%
        </span>
        {step(1, words.textLarger, 'text-h2')}
      </div>
      {/* On a phone the text is as wide as the screen whatever is chosen. */}
      <SegmentedControl<TextWidth>
        label={words.textWidth}
        options={TEXT_WIDTHS.map((id) => ({ id, label: words.textWidths[id] }))}
        value={look.width}
        onChange={(width) => onChange({ width })}
        className="w-full max-sm:hidden"
      />
    </div>
  )
}
