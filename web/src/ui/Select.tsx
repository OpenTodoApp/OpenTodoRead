import type { SelectHTMLAttributes } from 'react'

/** For small fixed option sets, as OpenTodo's Select: a native select in the input's look. */
export function Select({ className = '', ...rest }: SelectHTMLAttributes<HTMLSelectElement>) {
  return <select className={`ui-input ${className}`} {...rest} />
}
