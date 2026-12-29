import type { Words } from '../i18n/words'
import { Button, Icon } from '../ui'

/** Opens the sidebar on a phone. It is the last thing at the top of every page, as the picture is on Today, so that a
 * title starts where the page does. */
export const MenuButton = ({
  words,
  onMenu,
  className = '',
}: {
  words: Words
  onMenu: () => void
  className?: string
}) => (
  <Button
    variant="ghost"
    className={`ui-btn--icon -me-3 size-11 shrink-0 lg:hidden ${className}`}
    aria-label={words.menu}
    aria-haspopup="dialog"
    onClick={onMenu}
  >
    <Icon name="menu" />
  </Button>
)
