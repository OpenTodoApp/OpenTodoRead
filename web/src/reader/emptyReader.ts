// For tests of what lies over the reader, such as the settings: what a server with nothing to read answers it.
const empty: [RegExp, unknown][] = [
  [/^\/items(\?|$)/, { items: [] }],
  [/^\/sources$/, { sources: [] }],
  [/^\/labels$/, { labels: [] }],
  [/^\/entities/, { entities: [] }],
  [/^\/pins$/, { pins: [], chosen: false }],
  [/^\/explore$/, { shelves: [] }],
  [/^\/watchers$/, { watchers: [] }],
  [/^\/suggestions$/, { suggestions: [] }],
  [/^\/today\/ideas$/, { proposals: [] }],
  [/^\/today\?/, { picks: [] }],
]

/** The answer for an address the reader asks, or undefined for the test's own. */
export function emptyReader(url: string, method = 'GET'): Response | undefined {
  if (method !== 'GET') return undefined
  const found = empty.find(([path]) => path.test(url.replace('/api/v1', '')))
  return found && new Response(JSON.stringify(found[1]), { status: 200 })
}
