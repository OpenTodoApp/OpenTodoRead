import { useState } from 'react'
import type { Words } from '../i18n/words'
import { Button, Icon, SegmentedControl, Switch } from '../ui'
import { Dialog } from './Dialog'
import { Popover } from './DecideMenus'
import {
  faces,
  setTextLook,
  TEXT_FACES,
  TEXT_FLOWS,
  TEXT_SIZES,
  TEXT_SPACINGS,
  TEXT_WIDTHS,
  textScale,
  useTextLook,
  type TextFlow,
  type TextLook,
  type TextSpacing,
  type TextWidth,
} from './textLook'

/** The button above an article for its text's size, spacing, width and type, and for reading it in pages. The menu hangs from the bar the button is in, so that it
 * stays on a phone's screen. */
export function TextLookMenu({
  words,
  onWidth,
  pages = false,
}: {
  words: Words
  onWidth?: () => void
  /** What is read here can be in pages. */
  pages?: boolean
}) {
  const look = useTextLook()
  const [open, setOpen] = useState(false)
  const wide = globalThis.matchMedia?.('(min-width: 1024px)').matches ?? true
  const panel = (
    <TextLookPanel
      words={words}
      look={look}
      pages={pages}
      onChange={(change) => {
        setTextLook(change)
        if (change.width) onWidth?.()
      }}
    />
  )
  return (
    // Away from the button beside it, which leaves the app.
    <div className="pointer-coarse:ms-2">
      <Button
        variant="ghost"
        size="sm"
        className={`ui-btn--icon ${open ? 'bg-selected text-strong' : ''}`}
        aria-label={words.textLook}

        aria-expanded={open}
        onClick={() => setOpen(!open)}
      >
        <Icon name="a-large-small" />
      </Button>
      {open && wide && (
        <Popover className="me-3 w-72" onClose={() => setOpen(false)}>
          {panel}
        </Popover>
      )}
      {open && !wide && (
        <Dialog title={words.textLook} words={words} onClose={() => setOpen(false)} sheet>
          <div className="-mx-2 -mt-2">{panel}</div>
        </Dialog>
      )}
    </div>
  )
}

/** The word over a row of choices; the row has it as its own name already. */
const Part = ({ className = '', children }: { className?: string; children: string }) => (
  <span aria-hidden="true" className={`-mb-1 px-1 pt-1 text-meta text-muted ${className}`}>
    {children}
  </span>
)

export function TextLookPanel({
  words,
  look,
  pages,
  onChange,
}: {
  words: Words
  look: TextLook
  pages?: boolean
  onChange: (change: Partial<TextLook>) => void
}) {
  const at = TEXT_SIZES.indexOf(look.size)
  const step = (by: number, label: string, glyph: string) => (
    <Button
      size="sm"
      className="h-9 flex-1 font-serif aria-disabled:cursor-default aria-disabled:opacity-40 max-lg:h-11"
      aria-label={label}
      data-tip={label}
      // Not disabled at the ends, so that the keyboard's focus stays on it.
      aria-disabled={!TEXT_SIZES[at + by]}
      onClick={() => TEXT_SIZES[at + by] && onChange({ size: TEXT_SIZES[at + by] })}
    >
      <span className={`${glyph} leading-none`}>A</span>
    </Button>
  )
  return (
    <div role="group" aria-label={words.textLook} className="flex flex-col gap-2 p-2">
      {pages && (
        <SegmentedControl<TextFlow>
          label={words.textFlow}
          options={TEXT_FLOWS.map((id) => ({ id, label: words.textFlows[id] }))}
          value={look.flow}
          onChange={(flow) => onChange({ flow })}
          className="w-full max-lg:*:min-h-11"
        />
      )}
      <div className="flex items-center gap-2">
        {step(-1, words.textSmaller, 'text-body')}
        <span role="status" className="w-14 text-center text-meta text-default tabular-nums">
          {Math.round(textScale[look.size] * 100)}%
        </span>
        {step(1, words.textLarger, 'text-h2')}
      </div>
      <Part>{words.textSpacing}</Part>
      <SegmentedControl<TextSpacing>
        label={words.textSpacing}
        options={TEXT_SPACINGS.map((id) => ({ id, label: words.textSpacings[id] }))}
        value={look.spacing}
        onChange={(spacing) => onChange({ spacing })}
        className="w-full max-lg:*:min-h-11"
      />
      {/* On a phone the text is as wide as the screen whatever is chosen. */}
      <Part className="max-sm:hidden">{words.textWidth}</Part>
      <SegmentedControl<TextWidth>
        label={words.textWidth}
        options={TEXT_WIDTHS.map((id) => ({ id, label: words.textWidths[id] }))}
        value={look.width}
        onChange={(width) => onChange({ width })}
        className="w-full max-sm:hidden"
      />
      <div className="mt-1 border-t border-soft px-1 pt-2">
        <Switch checked={look.names} onChange={(names) => onChange({ names })} label={words.atlas.inText} />
      </div>
      {/* Each name is in its own type: the list is the sample. */}
      <div role="radiogroup" aria-label={words.textFace} className="mt-1 border-t border-soft pt-2">
        {TEXT_FACES.map((id) => (
          <label
            key={id}
            className="flex min-h-9 cursor-pointer items-center gap-3 rounded-control px-2 text-title font-normal text-default hover:bg-hover has-focus-visible:outline-2 has-focus-visible:outline-focus has-checked:text-strong pointer-coarse:min-h-11"
            style={{ fontFamily: faces[id] || 'var(--read-usual)' }}
          >
            <input
              type="radio"
              name="text-face"
              className="sr-only"
              checked={look.face === id}
              onChange={() => onChange({ face: id })}
            />
            <span className="flex-1">{words.textFaces[id]}</span>
            {look.face === id && <Icon name="check" size="sm" className="text-accent" />}
          </label>
        ))}
      </div>
    </div>
  )
}
