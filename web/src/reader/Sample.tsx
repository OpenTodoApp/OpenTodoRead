import type { Item } from '../api'

/** The newest few articles that something being made would take, under how many they are. */
export function Sample({ line, items }: { line: string; items: Item[] }) {
  return (
    <div role="status" className="space-y-2">
      <p className="text-meta text-default">{line}</p>
      {items.length > 0 && (
        <ul className="space-y-1">
          {items.map((it) => (
            <li key={it.id} className="flex min-w-0 gap-2 text-meta">
              <span className="shrink-0 text-muted">{it.source}</span>
              <span className="min-w-0 truncate text-default">{it.title}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
