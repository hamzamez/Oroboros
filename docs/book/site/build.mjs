// Prepares the book's chapters for the site. The chapters in docs/book stay as they are (plain
// Markdown the checker reads); this writes transformed copies into ./src:
//   - a fenced block gets its label and, where the chapter left it untagged, its language
//     (Oroboros source is tagged `oro` in the chapters themselves);
//   - a link that leaves the book points at the repository;
//   - a `##` heading gets the address contents.mjs gives it, which does not change with its number;
//   - a page at each chapter's old address sends its reader to the new one;
//   - text that the site's template engine would read as its own is escaped.
// Usage: node build.mjs [BOOK_DIR] [REPO_URL]
import fs from 'node:fs'
import path from 'node:path'
import { readBook, sections } from './contents.mjs'

const BOOK = path.resolve(process.argv[2] ?? process.env.BOOK_DIR ?? '..')
const REPO = (process.argv[3] ?? process.env.REPO_URL ?? 'https://github.com/hamzamez/Oroboros').replace(/\/$/, '')
const OUT = path.resolve('src')

fs.rmSync(OUT, { recursive: true, force: true })
fs.mkdirSync(OUT, { recursive: true })

const { contents, chapters } = readBook(BOOK)
const names = new Set(chapters.map(c => c.name))

// Which language a fenced block is in, from the checker's directive just above it.
function langFor(directive, lang, body) {
  if (directive) {
    const [kind, ...rest] = directive.split(/\s+/)
    const arg = rest.join(' ')
    if (kind === 'file' || kind === 'part') {
      if (/\.oro(\.txt)?\b/.test(arg)) return 'oro'
      return lang
    }
    // What `oro` printed is the language again, unless it is a refusal.
    if (kind === 'oro') return /^\s*oro:/.test(body) ? 'text' : lang === 'go' || /^\s*[\w.?-]+ =/m.test(body) ? 'oro' : lang || 'text'
    return lang || 'text'
  }
  // A block the checker does not read. Oroboros is tagged `oro` in the chapters; these two rules
  // catch a block written with the old tag or with none.
  if (lang === 'go' && !/^\s*(func |package |import |type |var )/m.test(body) &&
      /(∈|∪|\bfn\b|^\s*use |\bset |\bloop\b|:= )/m.test(body)) return 'oro'
  if (!lang && /^\s*(pub |export )?(fn \w+\(|set \w+.* = |use \w+\s*$)/.test(body.trimStart().split('\n')[0]) && !/⟶/.test(body)) return 'oro'
  return lang
}

// The label above a checked block: what it is, for which target, and of which file. The checker's
// directive says all three, and the page does not show the directive.
const TARGETS = { go: 'Go', browser: 'Browser', node: 'Node', js: 'JavaScript', java: 'Java',
  windows: 'Windows', windows32: 'Windows, 32-bit' }
const EMITTED = { go: 'Go', js: 'JavaScript', javascript: 'JavaScript', java: 'Java', llvm: 'LLVM IR' }
function caption(directive, lang, body) {
  if (!directive) return null
  const words = directive.split(/\s+/)
  const kind = words[0]
  const checked = words.includes('-checked')
  const rest = words.slice(1).filter(w => w !== '-checked')
  const hasTarget = !['file', 'part', 'portable'].includes(kind)
  const target = hasTarget ? rest[0] : null
  const file = (hasTarget ? rest[1] : rest[0]) ?? ''
  const name = file.split('/').pop().replace(/\.oro\.txt$/, '.oro')
  let what, tone = 'plain'
  switch (kind) {
    case 'file': what = 'File'; break
    case 'part': what = 'Part of'; break
    case 'run': what = 'Output'; tone = 'out'; break
    case 'build': what = 'Refused by the build'; tone = 'no'; break
    case 'gen': what = EMITTED[lang] ? `Compiled to ${EMITTED[lang]}` : 'The compiler says'; tone = EMITTED[lang] ? 'gen' : 'say'; break
    case 'oro':
      if (/^\s*oro:/.test(body)) { what = 'The compiler says'; tone = 'say' } else { what = 'After staging'; tone = 'gen' }
      break
    case 'core': what = 'After staging, as core terms'; tone = 'gen'; break
    case 'ir': what = 'The IR'; tone = 'gen'; break
    case 'intervals': what = 'What the compiler proved'; tone = 'say'; break
    case 'portable': what = 'Which targets accept it'; tone = 'say'; break
    default: return null
  }
  const esc = t => t.replace(/&/g, '&amp;').replace(/</g, '&lt;')
  const chips = []
  if (target) chips.push(`<span class="cap-target">${esc(TARGETS[target] ?? 'target ' + target)}</span>`)
  if (checked) chips.push('<span class="cap-target">-checked</span>')
  const where = kind === 'file' || kind === 'part' ? '' : `<span class="cap-file">${esc(name)}</span>`
  const head = kind === 'file' || kind === 'part'
    ? `<span class="cap-what">${what}</span><span class="cap-name">${esc(name)}</span>`
    : `<span class="cap-what">${what}</span>${chips.join('')}`
  return `<div class="cap cap-${tone}">${head}${where}</div>`
}

function rewriteLink(target, file) {
  if (/^(https?:|#|mailto:)/.test(target)) return target
  const [p, hash] = target.split('#')
  if (p === '' || (/^[\w-]+\.md$/.test(p) && names.has(p.slice(0, -3)))) return target   // this chapter, or another
  if (p === 'README.md') return './' + (hash ? '#' + hash : '')
  const abs = path.posix.normalize(path.posix.join('docs/book', p))
  const kind = /\.[A-Za-z0-9]+$/.test(abs) ? 'blob' : 'tree'
  return `${REPO}/${kind}/main/${abs}${hash ? '#' + hash : ''}`
}

function transform(text, file) {
  const lines = text.split('\n')
  const ids = new Map(sections(text).map(s => [s.at, s.id]))
  const out = []
  let directive = null
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]
    const d = line.match(/^<!--\s*(.*?)\s*-->\s*$/)
    if (d) { directive = d[1]; continue }                         // the checker's directive: not shown
    const fence = line.match(/^(\s*)```(\w*)\s*$/)
    if (fence) {
      let j = i + 1
      while (j < lines.length && !/^\s*```\s*$/.test(lines[j])) j++
      const body = lines.slice(i + 1, j).join('\n')
      const cap = caption(directive, fence[2], body)
      if (cap) out.push(fence[1] + cap, '')
      out.push(`${fence[1]}\`\`\`${langFor(directive, fence[2], body) || 'text'}`)
      out.push(...lines.slice(i + 1, j + 1))
      i = j
      directive = null
      continue
    }
    if (line.trim() !== '') directive = null
    if (ids.has(i)) { out.push(`${escapeProse(line)} {#${ids.get(i)}}`); continue }
    out.push(escapeProse(line.replace(/\]\(([^)\s]+)\)/g, (_, t) => `](${rewriteLink(t, file)})`)))
  }
  return out.join('\n')
}

// Outside code, `{{` and a bare `<word` would be read by the template engine.
function escapeProse(line) {
  return line.split(/(`[^`]*`)/).map((part, k) => {
    if (k % 2 === 1) return part
    return part.replace(/\{\{/g, '&#123;&#123;').replace(/<(?=[A-Za-z][^>]*(?:$|[^>]*$))/g, '&lt;')
  }).join('')
}

// The sidebar is contents.json's parts, in its order.
const grouped = [...contents.parts, ...(contents.reference ? [contents.reference] : [])].map(part => ({ text: part.title, collapsed: false, items: [] }))
for (const c of chapters) {
  fs.writeFileSync(path.join(OUT, c.name + '.md'), transform(c.text, c.name + '.md'))
  grouped.find(g => g.text === c.part).items.push({ text: (c.number === null ? c.title : `${c.number}. ${c.title}`).replace(/`/g, ''), link: '/' + c.name })
}
fs.writeFileSync(path.join(OUT, 'sidebar.json'), JSON.stringify(grouped, null, 2))

// A chapter's address was its number and its name until 2027-01-01, and those addresses are in
// other people's pages. Each still answers, and sends its reader on.
for (const [old, name] of Object.entries(contents.moved ?? {})) {
  const c = chapters.find(c => c.name === name)
  if (!c) throw new Error(`contents.json: ${old} moved to ${name}, which is no chapter`)
  fs.writeFileSync(path.join(OUT, old + '.md'), `---
title: ${JSON.stringify(c.title.replace(/`/g, ''))}
sidebar: false
aside: false
head:
  - - meta
    - http-equiv: refresh
      content: 0; url=./${name}
---

This chapter has moved: [${c.title}](./${name}.md).
`)
}

fs.writeFileSync(path.join(OUT, 'index.md'), `---
layout: home
hero:
  name: Oroboros
  text: The book
  tagline: A small language that lives on its hosts, one brick at a time. Every example on these pages is compiled and run by the compiler it describes.
  actions:
    - theme: brand
      text: Start with the tour
      link: /tour
    - theme: alt
      text: From a file to a program
      link: /compiling
    - theme: alt
      text: Windows programming, a tutorial
      link: https://hamzamez.github.io/tinyretropad/
    - theme: alt
      text: Ask a question
      link: ${REPO}/discussions
---
`)
console.log(`prepared ${chapters.length} chapters from ${BOOK}`)
