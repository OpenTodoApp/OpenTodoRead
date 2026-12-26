import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { test } from 'node:test'

const script = join(import.meta.dirname, 'ios-changed.sh')

test('a release sends the iPhone app only when the app changed', () => {
  const dir = mkdtempSync(join(tmpdir(), 'ios-changed-'))
  const run = (cmd, ...args) => execFileSync(cmd, args, { cwd: dir, encoding: 'utf8' }).trim()
  const release = (tag, file) => {
    mkdirSync(join(dir, file, '..'), { recursive: true })
    writeFileSync(join(dir, file), tag)
    run('git', 'add', '-A')
    run('git', '-c', 'user.name=t', '-c', 'user.email=t@example.com', '-c', 'commit.gpgsign=false', 'commit', '-qm', tag)
    run('git', 'tag', tag)
    return run(script, tag)
  }
  try {
    run('git', 'init', '-q')
    assert.equal(release('v0.1.0', 'mobile/ios/Read/ReadApp.swift'), 'true') // the first
    assert.equal(release('v0.2.0', 'web/src/App.tsx'), 'false')
    assert.equal(release('v0.3.0', 'mobile/ios/store/app-store.md'), 'false')
    assert.equal(release('v0.4.0-rc.1', 'mobile/ios/Read/ShellView.swift'), 'true')
    assert.equal(release('v0.4.0', 'web/src/App.tsx'), 'true') // compared with 0.3.0, not with the candidate
    // Held: its app changed and stays here, and the next release sends it although it changed nothing itself.
    mkdirSync(join(dir, 'scripts/release'), { recursive: true })
    writeFileSync(join(dir, 'scripts/release/held-from-apple'), '# why\nv0.5.0 0.4.0 is in review\n')
    assert.equal(release('v0.5.0', 'mobile/ios/Read/ShellView.swift'), 'false')
    assert.equal(release('v0.6.0', 'web/src/App.tsx'), 'true')
    assert.equal(release('v0.7.0', 'web/src/App.tsx'), 'false')
    assert.throws(() => run(script, 'v9.9.9'))
  } finally {
    rmSync(dir, { recursive: true, force: true })
  }
})
