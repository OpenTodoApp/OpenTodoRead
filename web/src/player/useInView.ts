import { useEffect, useState } from 'react'

/** Whether most of an element is in the window: what plays there has `data-episode-here`, and the bar steps aside. */
export function useInView(): [(el: HTMLElement | null) => void, boolean] {
  const [el, setEl] = useState<HTMLElement | null>(null)
  const [here, setHere] = useState(false)
  useEffect(() => {
    if (!el || typeof IntersectionObserver !== 'function') return
    // Shown a moment after it came, it is seen twice at once: the last one counts.
    const o = new IntersectionObserver((seen) => setHere(seen.at(-1)!.isIntersecting), { threshold: 0.6 })
    o.observe(el)
    return () => o.disconnect()
  }, [el])
  return [setEl, here]
}
