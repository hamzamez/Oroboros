// Prepares the book's chapters for the site. The chapters in docs/book stay as they are (plain
// Markdown the checker reads); this writes transformed copies into ./src:
//   - a fenced block gets its label and, where the chapter left it untagged, its language
//     (Oroboros source is tagged `oro` in the chapters themselves);
//   - a link that leaves the book points at the repository;
//   - text that the site's template engine would read as its own is escaped.
// Usage: node build.mjs [BOOK_DIR] [REPO_URL]
import fs from 'node:fs'
import path from 'node:path'

const BOOK = path.resolve(process.argv[2] ?? process.env.BOOK_DIR ?? '..')
const REPO = (process.argv[3] ?? process.env.REPO_URL ?? 'https://github.com/hamzamez/Oroboros').replace(/\/$/, '')
const OUT = path.resolve('src')

fs.rmSync(OUT, { recursive: true, force: true })
fs.mkdirSync(OUT, { recursive: true })

const chapters = fs.readdirSync(BOOK).filter(f => /^\d\d-.*\.md$/.test(f)).sort()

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
  if (/^\d\d-[\w-]+\.md$/.test(p)) return target                 // another chapter
  if (p === 'README.md') return './' + (hash ? '#' + hash : '')
  const abs = path.posix.normalize(path.posix.join('docs/book', p))
  const kind = /\.[A-Za-z0-9]+$/.test(abs) ? 'blob' : 'tree'
  return `${REPO}/${kind}/main/${abs}${hash ? '#' + hash : ''}`
}

function transform(text, file) {
  const lines = text.split('\n')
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

const sidebar = []
for (const f of chapters) {
  const text = fs.readFileSync(path.join(BOOK, f), 'utf8')
  const title = (text.match(/^#\s+(.*)$/m)?.[1] ?? f).replace(/`/g, '')
  fs.writeFileSync(path.join(OUT, f), transform(text, f))
  sidebar.push({ text: title, link: '/' + f.replace(/\.md$/, '') })
}

// The parts of the book, as the README's table of chapters has them.
const parts = [
  ['Before the bricks', 0, 1], ['I. How a program is run before its inputs exist', 2, 6],
  ['II. What a program computes with', 7, 12], ['III. Repetition and state', 13, 16],
  ['IV. Being right', 17, 20], ['V. Languages and machines', 21, 22], ['VI. The world outside', 23, 25], ['VII. Many at once', 26, 26],
  ['VIII. Whole programs', 27, 28],
]
const grouped = parts.map(([text, a, b]) => ({ text, collapsed: false, items: sidebar.slice(a, b + 1) }))
fs.writeFileSync(path.join(OUT, 'sidebar.json'), JSON.stringify(grouped, null, 2))

fs.writeFileSync(path.join(OUT, 'index.md'), `---
layout: home
hero:
  name: Oroboros
  text: The book
  tagline: A small language that lives on its hosts, one brick at a time. Every example on these pages is compiled and run by the compiler it describes.
  actions:
    - theme: brand
      text: Start with the tour
      link: /01-tour
    - theme: alt
      text: From a file to a program
      link: /00-compiling
    - theme: alt
      text: Windows programming, a tutorial
      link: https://hamzamez.github.io/tinyretropad/
    - theme: alt
      text: Ask a question
      link: ${REPO}/discussions
---
`)
console.log(`prepared ${chapters.length} chapters from ${BOOK}`)
