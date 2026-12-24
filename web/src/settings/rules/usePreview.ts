import { useEffect, useState } from 'react'
import { api, type RuleBody, type RulePreview } from '../../api'

/** Asked a moment after the conditions stop changing; what was seen stays until the new answer comes. */
export function usePreview(body: RuleBody | undefined): RulePreview | undefined {
  const [seen, setSeen] = useState<RulePreview>()
  const sig = body && JSON.stringify(body.when)
  useEffect(() => {
    if (!sig) return
    let live = true
    const t = setTimeout(() => {
      // Only what it takes counts here; an action not finished yet does not matter.
      api.previewRule({ when: JSON.parse(sig), then: [{ do: 'read' }] }).then(
        (got) => live && setSeen(got),
        () => {},
      )
    }, 250)
    return () => {
      live = false
      clearTimeout(t)
    }
  }, [sig])
  return sig ? seen : undefined
}
