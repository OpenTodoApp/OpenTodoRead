import type { Item } from '../api'

/** Where the original of an article is: its page, or the file it came from. A newsletter has none. */
export const originalOf = (item: Pick<Item, 'id' | 'url' | 'file'>) =>
  item.url || (item.file ? `/api/v1/items/${item.id}/file` : '')
