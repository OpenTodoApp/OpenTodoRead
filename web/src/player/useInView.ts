import { useEffect, useState } from 'react'

/** Whether most of an element is in the window: what plays there has `data-episode-here`, and the bar steps aside. */
export function useInView(): [(el: HTMLElement | null) => void, boolean] {
  const [el, setEl] = useState<HTMLElement | null>(null)
  const [here, setHere] = useState(false)
  useEffect(() => {
    if (!el || typeof IntersectionObserver !== 'function') return
    const o = new IntersectionObserver(([e]) => setHere(e.isIntersecting), { threshold: 0.6 })
    o.observe(el)
    return () => o.disconnect()
  }, [el])
  return [setEl, here]
}
