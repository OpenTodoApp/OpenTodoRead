/** Where the person's Read is. Every request goes there, with their token, and nowhere else. */
export class Read {
  constructor(address, token) {
    this.address = address
    this.token = token
  }

  async ask(method, path, body) {
    let answer
    try {
      answer = await fetch(this.address + path, {
        method,
        credentials: 'omit',
        headers: { Authorization: `Bearer ${this.token}`, ...(body && { 'Content-Type': 'application/json' }) },
        body: body && JSON.stringify(body),
      })
    } catch {
      throw new Error('unreachable')
    }
    if (answer.status === 401 || answer.status === 403) throw new Error('refused')
    if (answer.status === 413) throw new Error('tooLong')
    if (!answer.ok) throw new Error(answer.status === 400 ? 'noPage' : 'unreachable')
    try {
      return answer.status === 204 ? {} : await answer.json()
    } catch {
      throw new Error('unreachable') // something else answers at this address
    }
  }

  /** Throws unless a Read answers there and accepts the token. */
  async check() {
    if (!(await this.ask('GET', '/api/v1/sources')).sources) throw new Error('unreachable')
  }

  async later({ url, title, html, transcript }) {
    return (await this.ask('POST', '/api/v1/saved', { url, title, html, transcript })).item
  }

  /** Gives an article Read has the whole text of its page; false when it has none there. Nothing else is saved. */
  async fill({ url, title, html }) {
    return !!(await this.ask('POST', '/api/v1/saved', { url, title, html, fill: true })).item
  }

  async keep(id) {
    return (await this.ask('POST', '/api/v1/memory', { itemId: id })).kept
  }

  async highlight(id, quote) {
    const kept = await this.keep(id)
    try {
      return await this.ask('POST', `/api/v1/memory/${kept.id}/marks`, { quote, at: 0 })
    } catch (e) {
      throw e.message === 'noPage' ? new Error('notThere') : e
    }
  }
}

/** What a person types as an address: the origin, with https when they write none; empty when it is no address. */
export function originOf(typed) {
  const text = typed.trim()
  try {
    const u = new URL(/^https?:\/\//i.test(text) ? text : `https://${text}`)
    return u.origin
  } catch {
    return ''
  }
}
