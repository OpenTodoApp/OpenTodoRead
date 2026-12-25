import type { Item } from '../api'

/** Where the original of an article is: its page, or the file it came from. A newsletter has none. */
export const originalOf = (item: Pick<Item, 'id' | 'url' | 'file'>) => item.url || (item.file ? fileOf(item.id) : '')

/** Whether its pages can be shown as they are: only a PDF has any. */
export const hasPages = (item: Pick<Item, 'file'>) => item.file === 'application/pdf'

/** The file an article came from, as it was brought. */
export const fileOf = (id: number) => `/api/v1/items/${id}/file`
