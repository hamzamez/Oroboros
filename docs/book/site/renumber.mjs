// Writes the book's numbers from contents.json (see contents.mjs for what a number is).
//
//   node renumber.mjs [BOOK_DIR]            write every number: titles, sections, the text of links
//   node renumber.mjs --link [BOOK_DIR]     first turn a bare "chapter 13" or "§13.8" in prose into a link
//   node renumber.mjs --check [BOOK_DIR]    write nothing; say what is wrong, and fail if anything is
//
// A reference is a link whose text is a number: `[chapter 13](loop.md)`, `[§13.8](loop.md#does-it-stop)`,
// or the bare number in a list, `chapters [18](claims.md) and [19](proofs.md)`. Where the link points is
// the reference; its text is written here. So after a chapter moves in contents.json, or a section
// moves in its file or to another, one run makes every number right again. --check also refuses a link
// to a chapter or a section that is not there, and a reference that is no link.
import fs from 'node:fs'
import path from 'node:path'
import { readBook, lines } from './contents.mjs'

const args = process.argv.slice(2)
const CHECK = args.includes('--check')
const LINK = args.includes('--link')
const BOOK = path.resolve(args.find(a => !a.startsWith('--')) ?? '..')

const { chapters } = readBook(BOOK)
const byName = new Map(chapters.map(c => [c.name, c]))
const complaints = []
const complain = (file, at, what) => complaints.push(`${path.basename(file)}:${at + 1}: ${what}`)

// The numbers as the files have them now, which a bare reference was written against.
const written = new Map()          // "13" -> chapter, "13.8" -> [chapter, section]
for (const c of chapters) {
  const n = c.text.match(/^#\s+(\d+)\.\s/m)?.[1]
  if (n !== undefined) written.set(n, c)
  for (const s of c.sections) {
    const m = c.text.split('\n')[s.at].match(/^## (\d+\.\d+) /)
    if (m) written.set(m[1], [c, s])
  }
}

// One line of prose as parts: code spans and links are kept apart from the plain text between them.
function parts(line) {
  return line.split(/(`[^`]*`|\[[^\]]*\]\([^)\s]*\))/)
}

function target(t, here) {
  const m = t.match(/^(?:([a-z0-9-]+)\.md)?(?:#([a-z0-9-]+))?$/)
  if (!m || (!m[1] && !m[2])) return null
  const c = m[1] ? byName.get(m[1]) : here
  if (!c) return null                                   // README.md, or a file outside the book
  return { c, id: m[2] }
}

// The text a link should have, where its text is a number.
function relabel(text, t, file, at) {
  const m = text.match(/^((?:[Cc]hapters?\s+)|§)?(\d+(?:\.\d+)?)$/)
  if (!m) return text
  const prefix = m[1] ?? ''
  if (t.c.number === null) { complain(file, at, `[${text}] is a number, and ${t.c.name}.md has none`); return text }
  if (!t.id) {
    if (m[2].includes('.')) complain(file, at, `[${text}] names a section and points at a chapter`)
    return prefix + t.c.number
  }
  const s = t.c.sections.find(s => s.id === t.id)
  if (!s || !s.numbered) return text                    // said below, as a link to no section
  return prefix + s.number
}

function link(c, here, id) {
  return (c === here ? '' : c.name + '.md') + (id ? '#' + id : '')
}

// A "§4.2" that follows the name of another document is that document's.
function foreign(before) {
  const b = before.replace(/(?:§[\d.]+[a-z]?(?:,| and)?\s*)+$/, '')
  const m = b.match(/\]\(([^)\s]*)\),?\s*$/)
  if (m) return !/^(?:[a-z0-9-]+\.md)?(?:#[a-z0-9-]+)?$/.test(m[1])     // after a link: foreign unless the link is the book's
  return /\.md,?\s*$/.test(b)                                         // after a document's bare name
}

function linkBare(plain, before, here, file, at) {
  plain = plain.replace(/\b([Cc]hapters?) (\d+)((?:, \d+)*(?:,? (?:and|to|or) \d+)?)/g, (all, word, first, rest) => {
    const one = n => {
      const c = written.get(n)
      if (!c || Array.isArray(c)) { complain(file, at, `"${word} ${n}": no such chapter`); return null }
      return c
    }
    if (!rest) {
      const c = one(first)
      return c ? `[${word} ${first}](${link(c, null)})` : all
    }
    let bad = false
    const out = (first + rest).replace(/\d+/g, n => { const c = one(n); if (!c) { bad = true; return n } return `[${n}](${link(c, null)})` })
    return bad ? all : `${word} ${out}`
  })
  // not "§3.3.5", another work's, nor "§1.2a"
  return plain.replace(/§(\d+\.\d+)(?!\.?\d|[a-z])/g, (all, n, off) => {
    if (foreign(before + plain.slice(0, off))) return all
    const w = written.get(n)
    if (!w) { complain(file, at, `"§${n}": no such section`); return all }
    return `[§${n}](${link(w[0], here, w[1].id)})`
  })
}

function rewrite(text, here, file) {
  const secAt = new Map((here?.sections ?? []).map(s => [s.at, s]))
  return lines(text).map(({ line, code }, at) => {
    if (code || /^<!--/.test(line)) return line
    if (here && /^#\s/.test(line)) return here.number === null ? `# ${here.title}` : `# ${here.number}. ${here.title}`
    const s = secAt.get(at)
    if (s) return s.numbered ? `## ${s.number} ${s.title}` : line
    // The README's table of chapters: the first cell is the number of the chapter the second links to.
    const row = line.match(/^\| *\d* *\| \[[^\]]*\]\(([a-z0-9-]+)\.md\)/)
    if (row && byName.has(row[1])) line = line.replace(/^\| *\d* *\|/, byName.get(row[1]).number === null ? '| |' : `| ${byName.get(row[1]).number} |`)
    let before = ''
    return parts(line).map(p => {
      let out = p
      const m = p.match(/^\[([^\]]*)\]\(([^)\s]*)\)$/)
      if (m) {
        const t = target(m[2], here)
        if (t) {
          if (t.id && !t.c.sections.some(s => s.id === t.id)) complain(file, at, `${p} points at no section of ${t.c.name}.md`)
          out = `[${relabel(m[1], t, file, at)}](${m[2]})`
        } else if (/^(\d\d-)?[a-z0-9-]+\.md(#.*)?$/.test(m[2]) && m[2] !== 'README.md' && !m[2].startsWith('README.md#')) {
          complain(file, at, `${p} points at no chapter`)
        }
      } else if (!p.startsWith('`') && here) {            // the README's prose is a log against the numbers of its day
        if (LINK) out = linkBare(p, before, here, file, at)
        else if (linkBare(p, before, here, file, -1) !== p) complain(file, at, `a reference that is no link, in "${p.trim().slice(0, 60)}"`)
      }
      before += p
      return out
    }).join('')
  }).join('\n')
}

let changed = 0
const files = [...chapters.map(c => [c.file, c]), [path.join(BOOK, 'README.md'), null]]
for (const [file, here] of files) {
  const text = here ? here.text : fs.readFileSync(file, 'utf8')
  const out = rewrite(text, here, file)
  if (out !== text) {
    changed++
    if (CHECK) complaints.push(`${path.basename(file)}: its numbers are not those of contents.json`)
    else fs.writeFileSync(file, out)
  }
}
for (const c of complaints) console.log(c)
console.log(`${chapters.length} chapters; ${CHECK ? 'would change' : 'changed'} ${changed} file(s); ${complaints.length} complaint(s)`)
if (CHECK && complaints.length) process.exit(1)
