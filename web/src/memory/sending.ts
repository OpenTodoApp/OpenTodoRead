import { api, pause, Refusal, type Imported } from '../api'

const MB = 1024 * 1024
/** What is in front of a server may take little at once: Cloudflare 100 MB, an Nginx nobody set up 1 MB. */
const LARGEST = 8 * MB
const SMALLEST = MB / 2
const TRIES = 6

/** Whether Read itself refused it, so that trying again would not help. */
const refused = (e: Refusal) => e.message !== '' && e.status < 500

/** Sends files in parts, each file once: the ones sent before are not sent again until forgotten. */
export class Sending {
  private readonly sent = new Map<Blob, string>()
  private largest = LARGEST

  /** The names the server gave these files. tell hears how much of them has gone, from 0 to 1, when it takes more than one part. */
  async send(files: Blob[], signal: AbortSignal, tell: (gone: number) => void): Promise<string[]> {
    const left = files.filter((f) => !this.sent.has(f))
    const all = left.reduce((n, f) => n + f.size, 0)
    let before = 0
    for (const file of left) {
      const upload = await this.one(file, signal, (n) => all > LARGEST && tell((before + n) / all))
      this.sent.set(file, upload)
      before += file.size
    }
    return files.map((f) => this.sent.get(f) ?? '')
  }

  /** Brings in these files, or says what is in them: sent if they were not, or if the server has dropped them since. tell
   * hears how much has gone, and nothing once all has. */
  async ask(files: Blob[], preview: boolean, signal: AbortSignal, tell: (gone?: number) => void): Promise<Imported> {
    const say = (gone?: number) => {
      if (!signal.aborted) tell(gone)
    }
    for (let again = false; ; again = true) {
      try {
        const uploads = await this.send(files, signal, say)
        say()
        return await api.importSaved(uploads, preview)
      } catch (e) {
        say()
        if (again || !(e instanceof Refusal) || e.code !== 'upload_gone') throw e
        this.sent.clear()
      }
    }
  }

  private async one(file: Blob, signal: AbortSignal, tell: (bytes: number) => void): Promise<string> {
    let upload = ''
    let at = 0
    let failed = 0
    tell(0)
    do {
      try {
        const r = await api.importPart(file.slice(at, at + this.largest), upload, at, signal)
        if (!r.upload) throw new Refusal(502, 'internal', '') // a page of something else, such as a sign-in
        upload = r.upload
        at = r.size
        failed = 0
        tell(at)
      } catch (e) {
        signal.throwIfAborted()
        if (!(e instanceof Refusal) || refused(e)) throw e
        const large = e.status === 413
        if (++failed >= TRIES || (large && this.largest <= SMALLEST)) throw e
        this.largest = Math.max(SMALLEST, this.largest / 2)
        if (!large) await pause(500 * 2 ** (failed - 1))
        signal.throwIfAborted()
      }
    } while (at < file.size)
    return upload
  }
}
