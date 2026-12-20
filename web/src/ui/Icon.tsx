import { ICONS, type IconName } from './icons'

export type { IconName }

const SIZES = { xs: 12, sm: 16, md: 20, lg: 24 } as const

/** A line icon in the current text colour; decorative unless it has a label. */
export function Icon({
  name,
  size = 'sm',
  label,
  className = '',
}: {
  name: IconName
  size?: keyof typeof SIZES
  label?: string
  className?: string
}) {
  const px = SIZES[size]
  const a11y = label ? { role: 'img', 'aria-label': label } : { 'aria-hidden': true as const }
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      width={px}
      height={px}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={px >= 20 ? 1.75 : 2}
      strokeLinecap="round"
      strokeLinejoin="round"
      className={`shrink-0 ${className}`}
      {...a11y}
      // Static path data from Lucide, never user input.
      dangerouslySetInnerHTML={{ __html: ICONS[name] }}
    />
  )
}
