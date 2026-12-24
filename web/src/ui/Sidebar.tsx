// OpenTodo's sidebar building blocks (its web/src/ui/patterns/Sidebar.tsx and app/SidebarBrandLine.tsx): one item for
// destinations, sources and labels, a group with its heading, and the brand line that ends the sidebar. The tones say
// what matters: the current place in the theme's accent, then the places, then what has something in it, then
// the rest. Icons and counts are quieter than names, and the person's own things carry the hue of their name.
import type { ButtonHTMLAttributes, ReactNode } from 'react'
import type { Hue } from './Chip'
import { Icon, type IconName } from './Icon'

const ACTIVE = 'bg-sidebar-current font-medium text-strong inset-ring inset-ring-current/10'
const IDLE = 'hover:bg-hover hover:text-default focus-visible:text-default'

/** A group heading's type. */
export const SIDEBAR_HEADING = 'text-hint font-semibold tracking-wide text-quiet uppercase'

export function SidebarItem({
  label,
  icon,
  hue,
  leading,
  count,
  active = false,
  quiet = false,
  iconOnly = false,
  className = '',
  type = 'button',
  ...rest
}: Omit<ButtonHTMLAttributes<HTMLButtonElement>, 'children'> & {
  label: ReactNode
  /** An icon from the set, or `leading` for a colour dot. */
  icon?: IconName
  /** The icon's own colour, where the row is one of the person's things. */
  hue?: Hue
  leading?: ReactNode
  /** A live count, shown quietly on the right. */
  count?: number
  active?: boolean
  /** Nothing waits here: the name steps back. */
  quiet?: boolean
  /** In the strip of icons: the label is read out and shown as a tooltip. */
  iconOnly?: boolean
}) {
  return (
    <button
      type={type}
      aria-current={active ? 'page' : undefined}
      data-tip={iconOnly && typeof label === 'string' ? label : undefined}
      data-tip-side={iconOnly ? 'right' : undefined}
      className={`flex min-h-8 w-full min-w-0 cursor-pointer items-center gap-2 rounded-control py-1 text-start text-body ${iconOnly ? 'justify-center px-0' : 'px-2'} ${active ? ACTIVE : `${IDLE} ${quiet ? 'text-quiet' : 'text-default'}`} ${className}`}
      {...rest}
    >
      {icon ? (
        <span
          data-hue={hue}
          className={`flex w-5 shrink-0 justify-center ${hue ? 'text-hue-solid' : active ? 'text-accent' : 'text-quiet'}`}
          aria-hidden="true"
        >
          <Icon name={icon} />
        </span>
      ) : leading ? (
        <span className="flex w-5 shrink-0 items-center justify-center">{leading}</span>
      ) : null}
      <span className={iconOnly ? 'sr-only' : 'min-w-0 flex-1 truncate'}>{label}</span>
      {count && !iconOnly ? (
        <span className={`text-meta tabular-nums ${active ? '' : 'text-quiet'}`}>{count}</span>
      ) : null}
    </button>
  )
}

/** A titled group of items: Folders, Sources, Labels. Collapsible groups show a chevron. */
export function SidebarGroup({
  title,
  open = true,
  onToggle,
  actions,
  children,
}: {
  title: string
  open?: boolean
  onToggle?: () => void
  actions?: ReactNode
  children: ReactNode
}) {
  return (
    <nav aria-label={title}>
      <div className={`flex items-center justify-between px-2 pt-4 pb-1 ${SIDEBAR_HEADING}`}>
        {onToggle ? (
          <button
            type="button"
            className="flex min-h-6 min-w-0 cursor-pointer items-center gap-1 rounded-chip uppercase hover:text-default"
            onClick={onToggle}
            aria-expanded={open}
          >
            <Icon name="chevron-right" size="xs" className={`transition-transform ${open ? 'rotate-90' : ''}`} />
            <span className="truncate">{title}</span>
          </button>
        ) : (
          <span className="flex min-h-6 items-center truncate">{title}</span>
        )}
        {actions && <span className="flex shrink-0 items-center gap-1 normal-case">{actions}</span>}
      </div>
      {open && <div className="space-y-0.5">{children}</div>}
    </nav>
  )
}

/** The brand line that ends the sidebar, as OpenTodo's: the mark, the name and the running version. */
export function BrandLine({ name, version, onClick }: { name: string; version?: string; onClick?: () => void }) {
  return (
    <button
      type="button"
      onClick={onClick}
      className="mt-1 flex h-6 w-full min-w-0 cursor-pointer items-center gap-1.5 rounded-control px-1.5 text-meta text-quiet hover:text-default"
    >
      <img src="/icon.svg" alt="" width={14} height={14} />
      <span className="min-w-0 truncate tabular-nums">{version ? `${name} ${version}` : name}</span>
    </button>
  )
}
