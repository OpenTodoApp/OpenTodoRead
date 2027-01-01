import { useCollectionHue } from './hues'

/** The colour of a collection before its name. */
export function Dot({ of, className = '' }: { of: string; className?: string }) {
  const hueOf = useCollectionHue()
  return (
    <span
      aria-hidden="true"
      data-hue={hueOf(of)}
      className={`size-2 shrink-0 rounded-full bg-hue-solid ${className}`}
    />
  )
}
