import { h } from 'vue'
import DefaultTheme from 'vitepress/theme'
import TextSize from './TextSize.vue'
import './book.css'

export default {
  extends: DefaultTheme,
  Layout: () => h(DefaultTheme.Layout, null, { 'nav-bar-content-after': () => h(TextSize) }),
}
