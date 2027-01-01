import { createContext, useContext } from 'react'
import type { ToLay } from '../api'

/** What goes on a table, and what a new one made for it is called. */
export type Laying = { what: ToLay; name?: string }

/** Asks which table something goes on; absent where nothing can. Given once by the reader, so that an article, a
 * highlight, a collection and many articles at once all offer it the same way. */
export const LayOn = createContext<((laying: Laying) => void) | undefined>(undefined)
export const useLayOn = () => useContext(LayOn)
