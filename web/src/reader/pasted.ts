/** The kinds of file that Read makes an article of. */
export const FILES =
  '.epub,.pdf,.docx,.md,.markdown,.txt,.html,.htm,.png,.jpg,.jpeg,.gif,.webp,application/epub+zip,application/pdf,application/vnd.openxmlformats-officedocument.wordprocessingml.document,text/markdown,text/plain,text/html,image/png,image/jpeg,image/gif,image/webp'

/** Whether what was written is an address and not a text. */
export const isAddress = (s: string) => /^(https?:\/\/\S+|[^\s@/]+\.[^\s@/.]{2,}(\/\S*)?)$/i.test(s.trim())

const markdown = /^(#{1,6} |[-*+] |\d+\. |> |```)|\]\(|\*\*\S/m

/** A pasted text as the file it would be: its first line is the title when it is short enough to be one. */
export function asFile(text: string): File {
  const [first = '', ...rest] = text.trim().split('\n')
  const line = first.replace(/^#+\s+/, '').trim()
  const alone = [...line].length <= 80 && rest.some((l) => l.trim())
  const title = alone || [...line].length <= 80 ? line : `${[...line].slice(0, 79).join('')}…`
  // A name with a slash would be a path.
  const name = title.replace(/[/\\]/g, '∕')
  const body = alone ? rest.join('\n').trim() : text.trim()
  // In Markdown a new line alone goes on with the paragraph; in what was copied from anywhere else it is one.
  return markdown.test(text)
    ? new File([body], name + '.md')
    : new File([body.replace(/\s*\n\s*/g, '\n\n')], name + '.txt')
}

/** A picture on the clipboard has no name of its own: it gets one. */
export function named(file: File, name: string): File {
  return file.type.startsWith('image/') && /^image\.\w+$/.test(file.name)
    ? new File([file], name + file.name.slice(5), { type: file.type })
    : file
}

/** What is on the clipboard, a text or a picture. Nothing where the browser does not give it, or the person says no: they
 * paste it themselves, in the window that opens. */
export async function pasted(): Promise<{ text?: string; files?: File[] }> {
  try {
    for (const of of await navigator.clipboard.read()) {
      // A text copied from a document may come with a picture of itself: the text is what one wants.
      if (of.types.includes('text/plain')) return { text: await (await of.getType('text/plain')).text() }
      const type = of.types.find((t) => t.startsWith('image/'))
      if (type) return { files: [new File([await of.getType(type)], `image.${type.slice(6)}`, { type })] }
    }
  } catch {
    // Said above.
  }
  return {}
}
