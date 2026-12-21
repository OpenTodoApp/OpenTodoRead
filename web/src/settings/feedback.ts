// The text and the links of "Something isn't working", as OpenTodo's web/src/lib/feedback.ts. The app sends nothing:
// each door opens a page or a message that the person sends themselves.
import { LINKS } from '../links'

/** The project's published mailbox, the same as OpenTodo's. */
export const FEEDBACK_EMAIL = 'info@open-todo.app'
/** A link longer than this may be cut by a browser or a mail program: the text is copied instead. */
export const URL_LIMIT = 1800
const TITLE_LIMIT = 80
const BROWSER_LIMIT = 120

export type FeedbackContext = { version: string; browser: string; language: string; offline: boolean }

/** The browser and its system in a few words, such as "Firefox 132 (X11; Linux x86_64)"; the user agent's start for
 * one it does not know. */
export function browserName(agent: string): string {
  const system = /\([^)]*\)/.exec(agent)?.[0] ?? ''
  const known =
    /(Edg|OPR|Firefox|FxiOS|CriOS)[a-zA-Z]*\/(\d+)/.exec(agent) ??
    /(Chrome)\/(\d+)/.exec(agent) ??
    /Version\/(?<v>\d+).*(Safari)/.exec(agent)
  if (!known) return agent.trim().slice(0, BROWSER_LIMIT)
  const name = known.groups?.v ? `Safari ${known.groups.v}` : `${known[1]} ${known[2]}`
  return `${name} ${system}`.trim().slice(0, BROWSER_LIMIT)
}

/** What the box ends with. The labels stay English, so that whoever reads the report understands them. */
export function contextBlock(c: FeedbackContext): string {
  return [
    '--',
    `OpenTodo Read ${c.version || 'unknown'}`,
    `Browser: ${c.browser}`,
    `Language: ${c.language}`,
    `Offline: ${c.offline ? 'yes' : 'no'}`,
  ].join('\n')
}

const CONTEXT_LINE = /^(--$|OpenTodo Read \S+$|Browser: |Language: |Offline: )/

/** The first line the person wrote, at most 80 characters; "Hello" when there is none. */
export function titleFor(text: string): string {
  const line = text
    .split('\n')
    .map((l) => l.trim())
    .find((l) => l !== '' && !CONTEXT_LINE.test(l))
  return line ? Array.from(line).slice(0, TITLE_LIMIT).join('') : 'Hello'
}

type Build = (title: string, body: string | null) => string

/** A new issue on the repository's bug form (it takes no blank ones): the text goes in "What happened?". */
export const githubUrl =
  (version: string): Build =>
  (title, body) => {
    const q = new URLSearchParams({ template: 'bug_report.yml', title })
    if (version) q.set('version', version)
    if (body !== null) q.set('what', body)
    return `${LINKS.issues}/new?${q.toString()}`
  }

/** A message to the mailbox, percent-encoded as mail programs read it. */
export const mailtoUrl: Build = (title, body) =>
  `mailto:${FEEDBACK_EMAIL}?subject=${encodeURIComponent(title)}` +
  (body === null ? '' : `&body=${encodeURIComponent(body)}`)

/** The link of a door, with the text when it fits; `cut` says the caller must copy the text for the person to paste. */
export function door(build: Build, text: string): { url: string; cut: boolean } {
  const title = titleFor(text)
  const url = build(title, text)
  return url.length <= URL_LIMIT ? { url, cut: false } : { url: build(title, null), cut: true }
}
