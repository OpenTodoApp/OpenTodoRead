import { useEffect, useRef } from 'react'

/** Opens a dialog as a modal: the focus stays in it, first on what has data-focus, and Escape closes it. */
export function useModal() {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const d = ref.current
    // Where showModal is missing (an old browser, the test DOM), the dialog is opened without its modality.
    if (!d || d.open) return
    if (d.showModal) d.showModal()
    else d.setAttribute('open', '')
    d.querySelector<HTMLElement>('[data-focus]')?.focus()
  }, [])
  return ref
}
