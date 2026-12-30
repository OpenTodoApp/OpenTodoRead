import { LINKS } from './links'
import { Icon } from './ui'

/** From the public demo to the project's website. The address is its own label, the same in every language. */
export function WebsiteLink({ className = '' }: { className?: string }) {
  return (
    <a
      className={`ui-btn ui-btn--secondary ${className}`}
      href={LINKS.website}
      target="_blank"
      rel="noopener noreferrer"
    >
      read.open-todo.app <Icon name="external-link" size="xs" />
    </a>
  )
}
