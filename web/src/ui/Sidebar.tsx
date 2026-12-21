// OpenTodo's sidebar building blocks (its web/src/ui/patterns/Sidebar.tsx and app/SidebarBrandLine.tsx): one item for
// destinations, sources and labels, a group with its heading, and the brand line that ends the sidebar. Quiet at
// rest, default on hover, strong on the neutral selected surface when active; colour is kept for state.
import type { ButtonHTMLAttributes, ReactNode } from 'react'
import { Icon, type IconName } from './Icon'

const ACTIVE = 'bg-selected font-medium text-strong'
const IDLE = 'text-muted hover:bg-hover hover:text-default focus-visible:text-default'

/** A group heading's type. */
export const SIDEBAR_HEADING = 'text-hint font-semibold tracking-wide text-faint uppercase'

export function SidebarItem({
  label,
  icon,
  leading,
  count,
  active = false,
  iconOnly = false,
  className = '',
  type = 'button',
  ...rest
}: Omit<ButtonHTMLAttributes<HTMLButtonElement>, 'children'> & {
  label: ReactNode
  /** An icon from the set, or `leading` for a colour dot. */
  icon?: IconName
  leading?: ReactNode
  /** A live count, shown quietly on the right. */
  count?: number
  active?: boolean
  /** In the strip of icons: the label is read out and shown as a tooltip. */
  iconOnly?: boolean
}) {
  return (
    <button
      type={type}
      aria-current={active ? 'page' : undefined}
      title={iconOnly && typeof label === 'string' ? label : undefined}
      className={`flex min-h-8 w-full min-w-0 cursor-pointer items-center gap-2 rounded-control py-1 text-start text-body ${iconOnly ? 'justify-center px-0' : 'px-2'} ${active ? ACTIVE : IDLE} ${className}`}
      {...rest}
    >
      {icon ? (
        <span className="flex w-5 shrink-0 justify-center" aria-hidden="true">
          <Icon name={icon} />
        </span>
      ) : leading ? (
        <span className="flex w-5 shrink-0 items-center justify-center">{leading}</span>
      ) : null}
      <span className={iconOnly ? 'sr-only' : 'min-w-0 flex-1 truncate'}>{label}</span>
      {count && !iconOnly ? (
        <span className={`text-meta tabular-nums ${active ? 'text-muted' : 'text-faint'}`}>{count}</span>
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
            className="flex min-h-6 min-w-0 cursor-pointer items-center gap-1 rounded-chip uppercase hover:text-muted"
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
      className="mt-1 flex h-6 w-full min-w-0 cursor-pointer items-center gap-1.5 rounded-control px-1.5 text-meta text-faint hover:text-muted"
    >
      <img src="/icon.svg" alt="" width={14} height={14} />
      <span className="min-w-0 truncate tabular-nums">{version ? `${name} ${version}` : name}</span>
    </button>
  )
}
