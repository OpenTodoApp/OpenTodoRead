import { describe, expect, it } from 'vitest'
import { browserName, contextBlock, door, githubUrl, mailtoUrl, titleFor, URL_LIMIT } from './feedback'

const context = contextBlock({ version: '0.4.0', browser: 'Firefox 132', language: 'it', offline: false })

describe('feedback', () => {
  it('ends the text with the version, browser, language and offline state, and nothing else', () => {
    expect(context).toBe('--\nOpenTodo Read 0.4.0\nBrowser: Firefox 132\nLanguage: it\nOffline: no')
  })

  it('names the browser in a few words', () => {
    const webkit = 'AppleWebKit/537.36 (KHTML, like Gecko)'
    expect(browserName(`Mozilla/5.0 (X11; Linux x86_64) ${webkit} Chrome/159.0.0.0 Safari/537.36`)).toBe(
      'Chrome 159 (X11; Linux x86_64)',
    )
    expect(browserName(`Mozilla/5.0 (Windows NT 10.0) ${webkit} Chrome/159.0.0.0 Safari/537.36 Edg/159.0`)).toBe(
      'Edg 159 (Windows NT 10.0)',
    )
    expect(browserName(`Mozilla/5.0 (Macintosh) ${webkit} Version/26.1 Safari/605.1.15`)).toBe('Safari 26 (Macintosh)')
    expect(browserName('x'.repeat(300))).toHaveLength(120)
  })

  it('titles the report with the first line the person wrote', () => {
    expect(titleFor(`\n\n${context}`)).toBe('Hello')
    expect(titleFor(`The list jumps\nwhen I scroll\n\n${context}`)).toBe('The list jumps')
    expect(titleFor('OpenTodo Read is great')).toBe('OpenTodo Read is great')
    expect(titleFor('a'.repeat(200))).toHaveLength(80)
  })

  it('opens the bug form with the text and the version in their fields', () => {
    const url = new URL(door(githubUrl('0.4.0'), 'It broke').url)
    expect(url.origin + url.pathname).toBe('https://github.com/OpenTodoApp/OpenTodoRead/issues/new')
    expect(Object.fromEntries(url.searchParams)).toEqual({
      template: 'bug_report.yml',
      title: 'It broke',
      version: '0.4.0',
      what: 'It broke',
    })
  })

  it('writes the message to the mailbox, percent-encoded', () => {
    expect(door(mailtoUrl, 'a & b\nc').url).toBe('mailto:info@open-todo.app?subject=a%20%26%20b&body=a%20%26%20b%0Ac')
  })

  it('leaves out a text too long for a link, and says so', () => {
    const long = door(mailtoUrl, 'x'.repeat(URL_LIMIT))
    expect(long.cut).toBe(true)
    expect(long.url).not.toContain('body=')
  })
})
