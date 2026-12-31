import type { ReactNode } from 'react'

// The marks of the family's apps, as OpenTodo draws them (its web/src/ui/icons/brand.svg and family.svg, AGPL-3.0): the
// tray, or the frame of an app, in the text's colour.
const frame = (
  <>
    <path d="M645 362h763a162 162 0 0 1 162 162v762" stroke="var(--brand-green-deep)" strokeWidth="161" />
    <path d="M362 645v763a162 162 0 0 0 162 162h762" stroke="currentColor" strokeWidth="161" />
  </>
)
const marks = {
  opentodo: {
    viewBox: '2 2 20 20',
    body: (
      <>
        <path
          d="M6 11.5 4.5 13v4.5a2 2 0 0 0 2 2h11a2 2 0 0 0 2-2V13L18 11.5"
          stroke="currentColor"
          strokeWidth="2.2"
        />
        <path d="m8 8 4 4 7.5-7.5" stroke="var(--brand-green)" strokeWidth="2.2" />
      </>
    ),
  },
  family: {
    viewBox: '230 230 1472 1472',
    body: (
      <>
        {frame}
        <path d="m641 948 194 194 415-415" stroke="var(--brand-green)" strokeWidth="145" />
      </>
    ),
  },
  read: {
    viewBox: '230 230 1472 1472',
    body: (
      <>
        {frame}
        <path d="M680 760h570M680 966h570M680 1172h360" stroke="var(--brand-green)" strokeWidth="130" />
      </>
    ),
  },
  wall: {
    viewBox: '230 230 1472 1472',
    body: (
      <>
        {frame}
        <g fill="var(--brand-green)">
          <rect x="650" y="690" width="280" height="560" rx="60" />
          <rect x="1010" y="690" width="280" height="220" rx="60" />
          <rect x="1010" y="990" width="280" height="260" rx="60" />
        </g>
      </>
    ),
  },
} satisfies Record<string, { viewBox: string; body: ReactNode }>

export type MarkedApp = keyof typeof marks

/** Whether this version can draw an app. */
export const hasMark = (app: string): app is MarkedApp => Object.hasOwn(marks, app)

/** The mark of one of the family's apps; its name is said by what it is in. */
export function AppMark({ app }: { app: MarkedApp }) {
  return (
    <svg viewBox={marks[app].viewBox} className="size-5 shrink-0 max-lg:size-6" aria-hidden="true" focusable="false">
      <g fill="none" strokeLinecap="round" strokeLinejoin="round">
        {marks[app].body}
      </g>
    </svg>
  )
}
