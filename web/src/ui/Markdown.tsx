import { Fragment, type ReactNode } from 'react'
import { readMarkdown, type Span } from './markdownText'

type DrawLink = (href: string, text: ReactNode) => ReactNode

/** Light Markdown shown formatted, in the type of what is around it. Without link, a link is only its words: never give
 * one for a text that a source or a model wrote. */
export function Markdown({ source, link }: { source: string; link?: DrawLink }) {
  return (
    <div className="flex flex-col gap-2.5">
      {readMarkdown(source, !!link).map((b, i) => {
        if (b.kind === 'paragraph')
          return (
            <p key={i}>
              <Spans spans={b.spans} link={link} />
            </p>
          )
        if (b.kind === 'heading')
          return (
            <p key={i} role="heading" aria-level={3} className="font-semibold text-strong">
              <Spans spans={b.spans} link={link} />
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
                <Spans spans={it} link={link} />
              </li>
            ))}
          </List>
        )
      })}
    </div>
  )
}

function Spans({ spans, link }: { spans: Span[]; link?: DrawLink }) {
  return spans.map((s, i) => {
    if (s.kind === 'text') return <Fragment key={i}>{s.text}</Fragment>
    if (s.kind === 'code')
      return (
        <code key={i} className="rounded-chip bg-hover px-1 font-mono text-[0.9em]">
          {s.text}
        </code>
      )
    if (s.kind === 'link') return <Fragment key={i}>{link?.(s.href, <Spans spans={s.spans} />)}</Fragment>
    const Tag = s.kind
    return (
      <Tag key={i} className={s.kind === 'strong' ? 'font-semibold text-strong' : undefined}>
        <Spans spans={s.spans} link={link} />
      </Tag>
    )
  })
}
