import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import lang from './i18n/i18n'
import {router} from './router'

import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import 'element-plus/theme-chalk/dark/css-vars.css'
import './assets/main.css'

document.documentElement.lang=lang.lang==='zhCn'?'zh-CN':'en'
const app = createApp(App)
app.use(router)
app.use(createPinia())
app.use(ElementPlus) 
app.mount('#app')

const scheme = window.matchMedia('(prefers-color-scheme: dark)')
const syncTheme = () => document.documentElement.classList.toggle('dark', scheme.matches)
scheme.addEventListener('change', syncTheme)
syncTheme()
