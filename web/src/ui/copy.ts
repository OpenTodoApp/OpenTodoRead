/** Copies text and says whether it worked. A server reached over plain http on a home network has no
 * navigator.clipboard, so there the text is copied from a field that shows for no one. */
export async function copyText(text: string): Promise<boolean> {
  try {
    if (navigator.clipboard) {
      await navigator.clipboard.writeText(text)
      return true
    }
  } catch {
    // Refused: the older way may still work.
  }
  const back = document.activeElement
  const field = document.createElement('textarea')
  field.value = text
  field.readOnly = true
  field.className = 'sr-only'
  // What is outside an open dialog cannot be selected.
  ;(back?.closest('dialog') ?? document.body).append(field)
  field.select()
  let done = false
  try {
    done = document.execCommand('copy')
  } catch {
    // No way to copy here.
  }
  field.remove()
  if (back instanceof HTMLElement) back.focus()
  return done
}
