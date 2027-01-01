import type { ComponentProps } from 'react'
import { canChangeServer, tellApp } from './appShell'
import { Button } from './ui'

/** In the phone apps, the way to another server: out of the demo, or off a server typed wrong. The app asks for the
 * address again. */
export function ServerButton({
  label,
  size,
  variant = 'secondary',
}: { label: string } & Pick<ComponentProps<typeof Button>, 'size' | 'variant'>) {
  if (!canChangeServer()) return null
  return (
    <Button variant={variant} size={size} className="shrink-0" onClick={() => tellApp({ v: 1, kind: 'server' })}>
      {label}
    </Button>
  )
}
