// OpenTodo's settings section and row (its web/src/ui/patterns/SettingsSection.tsx, precision-settings D3): every
// section is flat, a body-size semibold heading, its one line, then rows between hairlines on a soft surface. No
// actions in the header: a section's action is a row's control.
import type { ReactNode } from 'react'
import { useId } from 'react'
import { Icon, type IconName } from './Icon'

export function SettingsSection({
  title,
  description,
  id,
  bare,
  children,
}: {
  title: string
  description?: ReactNode
  id?: string
  /** The section is titled like its page: it keeps its heading for assistive technology, not on screen. */
  bare?: boolean
  children: ReactNode
}) {
  const headingId = useId()
  return (
    <section id={id} aria-labelledby={headingId} className="min-w-0">
      <div className="min-w-0 px-0.5">
        <h2
          id={headingId}
          className={
            bare ? 'sr-only' : 'text-body font-semibold text-strong max-lg:px-1 max-lg:text-meta max-lg:text-muted'
          }
        >
          {title}
        </h2>
        {!bare && description && <p className="mt-1 text-meta text-muted max-lg:px-1">{description}</p>}
      </div>
      <div
        className={`${bare ? '' : 'mt-3 '}divide-y divide-soft rounded-card border border-soft bg-surface px-4 max-lg:rounded-phone-card max-lg:border-0`}
      >
        {children}
      </div>
    </section>
  )
}

/** A setting: its label and line, the current state beside the label, and its control at the end. Below 640 px a
 * control stacks under the label, except a switch (inline), which stays on the label's line. */
export function SettingRow({
  label,
  description,
  status,
  control,
  htmlFor,
  inline,
  icon,
}: {
  label: ReactNode
  description?: ReactNode
  status?: ReactNode
  control?: ReactNode
  /** id of the control, so the label names it. */
  htmlFor?: string
  inline?: boolean
  icon?: IconName
}) {
  const Label = htmlFor ? 'label' : 'div'
  return (
    <div
      className={`grid gap-3 py-4 ${
        inline
          ? `grid-cols-[minmax(0,1fr)_auto] ${icon ? 'items-start' : 'items-center'} sm:gap-8`
          : 'sm:grid-cols-[minmax(0,1fr)_auto] sm:items-center sm:gap-8'
      }`}
    >
      <div className={icon ? 'flex min-w-0 items-start gap-3' : 'min-w-0'}>
        {icon && (
          <span aria-hidden="true" className="flex h-6 shrink-0 items-center text-muted">
            <Icon name={icon} />
          </span>
        )}
        <div className="min-w-0">
          <div className="flex flex-wrap items-center gap-2">
            <Label {...(htmlFor ? { htmlFor } : {})} className="block text-body font-medium text-strong">
              {label}
            </Label>
            {status && <span className="text-meta text-default">{status}</span>}
          </div>
          {description && <p className="mt-1 text-meta leading-relaxed text-muted">{description}</p>}
        </div>
      </div>
      {control && (
        <div
          className={`flex flex-wrap items-center gap-2 [&_select]:min-w-44 ${inline ? 'justify-end' : 'sm:justify-end'}`}
        >
          {control}
        </div>
      )}
    </div>
  )
}
