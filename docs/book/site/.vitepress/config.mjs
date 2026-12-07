import fs from 'node:fs'
import { defineConfig } from 'vitepress'

const oro = JSON.parse(fs.readFileSync(new URL('../oro.tmLanguage.json', import.meta.url), 'utf8'))
const llvm = JSON.parse(fs.readFileSync(new URL('../llvm.tmLanguage.json', import.meta.url), 'utf8'))
const sidebar = JSON.parse(fs.readFileSync(new URL('../src/sidebar.json', import.meta.url), 'utf8'))

export default defineConfig({
  title: 'Oroboros',
  description: 'The Oroboros book',
  srcDir: 'src',
  base: process.env.SITE_BASE ?? '/',
  cleanUrls: true,
  lastUpdated: false,
  markdown: {
    languages: [{ ...oro, name: 'oro', aliases: ['oroboros'] }, { ...llvm, name: 'llvm' }],
    theme: { light: 'github-light', dark: 'github-dark' },
  },
  themeConfig: {
    sidebar,
    outline: { level: [2, 3], label: 'In this chapter' },
    search: { provider: 'local' },
    docFooter: { prev: 'Previous chapter', next: 'Next chapter' },
  },
})
