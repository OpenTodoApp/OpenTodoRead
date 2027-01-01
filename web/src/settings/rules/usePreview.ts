import { useEffect, useRef, useState } from 'react'
import { api, Refusal, type RuleBody, type RulePreview } from '../../api'
import { asks } from './model'

export type Preview = {
  seen: RulePreview | undefined
  /** Has the AI read the newest articles, for a rule on what they are about, or Read look at the pages of the newest, for one on
   * who may read them. */
  ask: () => void
  asking: boolean
  /** Why it could not: what the server said, or nothing when it was not reached. */
  problem: string | undefined
}

/** Asked a moment after the conditions stop changing; what was seen stays until the new answer comes. The AI reads only
 * when it is asked to, or at once for the conditions in first, which it has just written. */
export function usePreview(body: RuleBody | undefined, first?: string): Preview {
  const [seen, setSeen] = useState<RulePreview>()
  const [asked, setAsked] = useState<{ sig: string; seen?: RulePreview; problem?: string }>()
  const sig = body && JSON.stringify(body.when)
  // Only what it takes counts here; an action not finished yet does not matter.
  const taking = (when: string): RuleBody => ({ when: JSON.parse(when), then: [{ do: 'read' }] })

  function read(when: string) {
    setAsked({ sig: when })
    api.askRule(taking(when)).then(
      (got) => setAsked((a) => (a?.sig === when ? { sig: when, seen: got } : a)),
      (e) => setAsked((a) => (a?.sig === when ? { sig: when, problem: e instanceof Refusal ? e.message : '' } : a)),
    )
  }

  const done = useRef<string>(undefined)
  useEffect(() => {
    if (!sig) return
    if (sig === first && done.current !== sig && asks(taking(sig).when)) {
      done.current = sig
      read(sig)
    }
    let live = true
    const t = setTimeout(() => {
      api.previewRule(taking(sig)).then(
        (got) => live && setSeen(got),
        () => {},
      )
    }, 250)
    return () => {
      live = false
      clearTimeout(t)
    }
  }, [sig, first])

  const mine = asked?.sig === sig ? asked : undefined
  return {
    seen: sig ? (mine?.seen ?? seen) : undefined,
    ask: () => sig && read(sig),
    asking: !!mine && !mine.seen && mine.problem === undefined,
    problem: mine?.problem,
  }
}
