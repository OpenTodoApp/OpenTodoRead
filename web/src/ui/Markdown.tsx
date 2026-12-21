import { Fragment } from 'react'
import { readMarkdown, type Span } from './markdownText'

/** Light Markdown shown formatted, in the type of what is around it. */
export function Markdown({ source }: { source: string }) {
  return (
    <div className="flex flex-col gap-2.5">
      {readMarkdown(source).map((b, i) => {
        if (b.kind === 'paragraph')
          return (
            <p key={i}>
              <Spans spans={b.spans} />
            </p>
          )
        if (b.kind === 'heading')
          return (
            <p key={i} role="heading" aria-level={3} className="font-semibold text-strong">
              <Spans spans={b.spans} />
            </p>
          )
        const List = b.ordered ? 'ol' : 'ul'
        return (
          <List
            key={i}
            className={`flex flex-col gap-1.5 pl-5 marker:text-muted ${b.ordered ? 'list-decimal' : 'list-disc'}`}
          >
            {b.items.map((it, j) => (
              <li key={j} className="pl-0.5">
                <Spans spans={it} />
              </li>
            ))}
          </List>
        )
      })}
    </div>
  )
}

function Spans({ spans }: { spans: Span[] }) {
  return spans.map((s, i) => {
    if (s.kind === 'text') return <Fragment key={i}>{s.text}</Fragment>
    if (s.kind === 'code')
      return (
        <code key={i} className="rounded-chip bg-hover px-1 font-mono text-[0.9em]">
          {s.text}
        </code>
      )
    const Tag = s.kind
    return (
      <Tag key={i} className={s.kind === 'strong' ? 'font-semibold text-strong' : undefined}>
        <Spans spans={s.spans} />
      </Tag>
    )
  })
}
