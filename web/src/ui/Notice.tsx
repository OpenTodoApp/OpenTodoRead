// Notice, as OpenTodo's (ui/patterns/Notice.tsx): one line of status inside a section, such as a success or an error.
// Errors are alerts; the rest are status. An action sits beside the text, and moves under it when the space is narrow.
import type { ReactNode } from 'react'
import { Icon, type IconName } from './Icon'

export type NoticeTone = 'info' | 'success' | 'warning' | 'danger'

const TONE: Record<NoticeTone, { icon: IconName; className: string }> = {
  info: { icon: 'circle', className: 'bg-sunken text-default' },
  success: { icon: 'check', className: 'bg-success-soft text-on-success-soft' },
  warning: { icon: 'clock', className: 'bg-warning-soft text-on-warning-soft' },
  danger: { icon: 'x', className: 'bg-danger-soft text-on-danger-soft' },
}

export function Notice({
  tone = 'info',
  children,
  action,
}: {
  tone?: NoticeTone
  children: ReactNode
  action?: ReactNode
}) {
  const t = TONE[tone]
  return (
    <div
      role={tone === 'danger' ? 'alert' : 'status'}
      className={`flex items-start gap-2 rounded-control px-3 py-2 text-meta ${t.className}`}
    >
      <span className="mt-0.5 shrink-0">
        <Icon name={t.icon} />
      </span>
      <div className="flex min-w-0 flex-1 flex-wrap items-start gap-x-3 gap-y-2">
        <div className="min-w-0 grow basis-64 break-words">{children}</div>
        {action && <div className="max-w-full min-w-0">{action}</div>}
      </div>
    </div>
  )
}
