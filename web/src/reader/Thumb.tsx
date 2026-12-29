import { useState } from 'react'
import type { Item } from '../api'
import { small } from '../podcasts/Cover'

/** The picture of an article at the end of its row: beside the title where the row is narrow, before the buttons where it
 * is wide. Nothing where there is none, or where it does not come. */
export function Thumb({ item, className = '' }: { item: Item; className?: string }) {
  const [missing, setMissing] = useState('')
  if (!item.picture || item.picture === missing) return null
  return (
    <img
      src={small(item.picture)}
      alt=""
      draggable={false}
      loading="lazy"
      decoding="async"
      onError={() => setMissing(item.picture!)}
      className={`shrink-0 rounded-picture bg-sunken object-cover ${item.read ? 'opacity-60' : ''} ${className}`}
    />
  )
}

/** Its look in a narrow row, and in a wide one: the row holds both and shows one. */
export const narrowThumb = 'size-18 @2xl:hidden'
export const wideThumb = 'h-14 w-20 max-w-20 @max-2xl:hidden'
