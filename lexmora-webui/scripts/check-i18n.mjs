// Self-check: en/fa message parity + every literal t('...') key exists.
// Run: node scripts/check-i18n.mjs
import { readFileSync, readdirSync } from 'node:fs'
import { join } from 'node:path'

const srcDir = join(import.meta.dirname, '..', 'src')
const i18n = readFileSync(join(srcDir, 'i18n/index.ts'), 'utf8')
const enBlock = i18n.slice(i18n.indexOf('const en'), i18n.indexOf('const fa'))
const faBlock = i18n.slice(i18n.indexOf('const fa'))
const keysOf = (block) => new Set([...block.matchAll(/'([a-zA-Z0-9_.]+)':/g)].map((m) => m[1]))
const en = keysOf(enBlock)
const fa = keysOf(faBlock)

const problems = []
for (const k of en) if (!fa.has(k)) problems.push(`missing in fa: ${k}`)
for (const k of fa) if (!en.has(k)) problems.push(`missing in en: ${k}`)

function walk(dir) {
  return readdirSync(dir, { withFileTypes: true }).flatMap((e) =>
    e.isDirectory() ? walk(join(dir, e.name)) : [join(dir, e.name)]
  )
}
for (const file of walk(srcDir).filter((f) => /\.(vue|ts)$/.test(f) && !f.endsWith('i18n/index.ts'))) {
  const text = readFileSync(file, 'utf8')
  for (const m of text.matchAll(/\bt\('([a-zA-Z0-9_.]+)'/g)) {
    const key = m[1]
    // Plural bases resolve via `${key}.one` / `${key}.other`.
    if (!en.has(key) && !en.has(`${key}.one`) && !en.has(`${key}.other`)) {
      problems.push(`unresolved t('${key}') in ${file.replace(srcDir, 'src')}`)
    }
  }
}

if (problems.length) {
  console.error(problems.join('\n'))
  process.exit(1)
}
console.log(`i18n OK: ${en.size} keys in en and fa, all t() calls resolve.`)
