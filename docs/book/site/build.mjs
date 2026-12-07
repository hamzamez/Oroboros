// Prepares the book's chapters for the site. The chapters in docs/book stay as they are (plain
// Markdown the checker reads); this writes transformed copies into ./src:
//   - a fenced block of Oroboros source is tagged `oro` (in the repository it is tagged `go`);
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
    if (kind === 'oro') return lang === 'go' ? 'oro' : lang || 'text'
    return lang || 'text'
  }
  if (lang === 'go' && !/^\s*(func |package |import )/m.test(body) &&
      /(∈|^\s*(export |pub )?fn |^\s*use |^\s*set |\bloop\b|:= )/m.test(body)) return 'oro'
  return lang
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
  ['IV. Being right', 17, 19], ['V. The world outside', 20, 21], ['VI. Whole programs', 22, 24],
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
---
`)
console.log(`prepared ${chapters.length} chapters from ${BOOK}`)
