// The book's order, read from contents.json, and what the chapters' headings say: shared by
// build.mjs, which makes the site, and renumber.mjs, which writes the numbers.
//
// A chapter is docs/book/NAME.md, and its name never changes. Its number is its place in
// contents.json, and is written in three places only: its title (`# 13. Loops`), its numbered
// sections (`## 13.8 Does it stop?`) and the text of a link to it (`[chapter 13](loop.md)`,
// `[§13.8](loop.md#does-it-stop)`). renumber.mjs writes all three, so moving a chapter is one line
// of contents.json and one run.
import fs from 'node:fs'
import path from 'node:path'

// A heading's address: its title without its number, in small letters and hyphens. The site gives
// each `##` heading this id (build.mjs), so a link keeps working when the number changes.
export function slug(title) {
  return title.replace(/^\d+(\.\d+)?[a-z]?\.?\s+/, '').replace(/`/g, '').normalize('NFKD').toLowerCase()
    .replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '')
}

// The lines of a chapter, each with whether it is inside a fenced block.
export function lines(text) {
  const out = []
  let fence = false
  for (const line of text.split('\n')) {
    const isFence = /^\s*```/.test(line)
    out.push({ line, code: fence || isFence })
    if (isFence) fence = !fence
  }
  return out
}

// A chapter's sections: every `##` heading outside a block, with its id, unique in its file.
export function sections(text) {
  const seen = new Map()
  const out = []
  lines(text).forEach(({ line, code }, at) => {
    const m = !code && line.match(/^## (.*)$/)
    if (!m) return
    const numbered = /^\d+\.\d+[a-z]? /.test(m[1])
    const title = m[1].replace(/^\d+\.\d+[a-z]? /, '')
    let id = slug(title) || 'section'
    const n = (seen.get(id) ?? 0) + 1
    seen.set(id, n)
    if (n > 1) id += '-' + n
    out.push({ at, numbered, title, id })
  })
  return out
}

// The whole book in order: each chapter's name, file, number, title, text and sections, the number
// of each numbered section being its place among them.
export function readBook(BOOK) {
  const contents = JSON.parse(fs.readFileSync(path.join(BOOK, 'site', 'contents.json'), 'utf8'))
  const chapters = []
  let number = contents.first ?? 0
  for (const part of contents.parts) {
    for (const name of part.chapters) {
      const file = path.join(BOOK, name + '.md')
      const text = fs.readFileSync(file, 'utf8')
      const title = (text.match(/^#\s+(?:\d+\.\s+)?(.*)$/m)?.[1] ?? name).trim()
      const secs = sections(text)
      let k = 0
      for (const s of secs) if (s.numbered) s.number = `${number}.${++k}`
      chapters.push({ name, file, number, title, text, sections: secs, part: part.title })
      number++
    }
  }
  // The reference's pages have no number: they are looked up, not read in order.
  for (const name of contents.reference?.chapters ?? []) {
    const file = path.join(BOOK, name + '.md')
    const text = fs.readFileSync(file, 'utf8')
    const title = (text.match(/^#\s+(.*)$/m)?.[1] ?? name).trim()
    chapters.push({ name, file, number: null, title, text, sections: sections(text), part: contents.reference.title })
  }
  return { contents, chapters }
}
